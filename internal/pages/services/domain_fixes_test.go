package services

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"

	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"
)

func jakarta(t *testing.T) *time.Location {
	t.Helper()
	location, err := time.LoadLocation("Asia/Jakarta")
	must(t, err)
	return location
}

func newDomainFixture(t *testing.T) *rbacFixture {
	t.Helper()
	f := newRBACFixture(t)
	createModelTables(t, f.db,
		&models.WorkDay{}, &models.AttendanceRule{}, &models.JobVacancy{}, &models.Applicant{},
		&models.File{},
	)
	for _, query := range []string{
		"CREATE TABLE shift_work_days (shift_id text, work_day_id text, PRIMARY KEY (shift_id, work_day_id))",
		"CREATE TABLE work_plan_departments (work_plan_id text, department_id text, PRIMARY KEY (work_plan_id, department_id))",
		"CREATE TABLE work_task_assignees (work_task_id text, employee_id text, PRIMARY KEY (work_task_id, employee_id))",
	} {
		must(t, f.db.Exec(query).Error)
	}
	return f
}

func (f *rbacFixture) leaveBalance(t *testing.T, employee models.Employee, year, maxQuantity, used int) models.LeaveBalance {
	t.Helper()
	balance := models.LeaveBalance{ID: uuid.New(), CompanyProfileID: f.company, EmployeeID: employee.ID, Year: year, MaxQuantity: maxQuantity, Used: used}
	must(t, f.db.Create(&balance).Error)
	return balance
}

func (f *rbacFixture) usedDays(t *testing.T, id uuid.UUID) int {
	t.Helper()
	var balance models.LeaveBalance
	must(t, f.db.First(&balance, "id = ?", id).Error)
	return balance.Used
}

// ---------- recruitment (T-13, T-18, T-19) ----------

func (f *rbacFixture) vacancy(t *testing.T, published, closed time.Time) models.JobVacancy {
	t.Helper()
	job := models.JobVacancy{ID: uuid.New(), CompanyProfileID: f.company, Position: "Dev", PublishedDate: published, ClosedDate: closed, Qualifications: []byte("[]")}
	must(t, f.db.Create(&job).Error)
	return job
}

func TestPublicApplicationRequiresOpenVacancyOfThatCompany(t *testing.T) {
	f := newDomainFixture(t)
	storage := useFakeStorage(t)
	now := time.Now()
	open := f.vacancy(t, now.Add(-time.Hour), now.Add(time.Hour))
	closed := f.vacancy(t, now.Add(-2*time.Hour), now.Add(-time.Hour))
	service := NewApplicantService(f.db)
	apply := func(job, company uuid.UUID) error {
		_, err := service.CreateApplicant(&dto.ApplicantRequest{
			FullName: "A", Email: "a@example.com", BirthDate: "2000-01-01", CVFile: testFile(t, "cv.pdf"),
		}, job, company, "ip")
		return err
	}

	if err := apply(open.ID, f.otherCompany); !errors.Is(err, ErrVacancyClosed) {
		t.Fatalf("foreign company error = %v, want ErrVacancyClosed", err)
	}
	if err := apply(closed.ID, f.company); !errors.Is(err, ErrVacancyClosed) {
		t.Fatalf("closed vacancy error = %v, want ErrVacancyClosed", err)
	}
	if len(storage.puts) != 0 {
		t.Fatalf("files uploaded for rejected applications: %v", storage.puts)
	}
	if _, err := service.DetailJobVacancy(context.Background(), closed.ID); err == nil {
		t.Fatal("closed vacancy is visible publicly")
	}
}

func (f *rbacFixture) applicant(t *testing.T, email string) models.Applicant {
	t.Helper()
	job := f.vacancy(t, time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	applicant := models.Applicant{ID: uuid.New(), CompanyProfileID: f.company, JobVacancyID: job.ID, FullName: "Applicant", Email: email, Status: "Pending"}
	must(t, f.db.Create(&applicant).Error)
	return applicant
}

func TestApprovingApplicantCreatesWorkingEmployee(t *testing.T) {
	f := newDomainFixture(t)
	useFakeSMTP(t)
	applicant := f.applicant(t, "hire@example.com")
	service := NewApplicantManagementService(f.db, f.enforcer)
	approve := func(roleID string) error {
		_, err := service.UpdateApplicantStatus(context.Background(), applicant.ID, f.company, f.admin.UserID,
			&dto.ApprovalApplicantRequest{Status: "approved", RoleID: roleID}, "ip")
		return err
	}

	if err := approve(""); err == nil {
		t.Fatal("approved without a role")
	}
	// The founder has no position; this used to panic.
	must(t, approve(f.staffRole.ID.String()))

	var user models.User
	must(t, f.db.First(&user, "email = ?", "hire@example.com").Error)
	var employee models.Employee
	must(t, f.db.First(&employee, "user_id = ?", user.ID).Error)
	if employee.RoleID != f.staffRole.ID || employee.PositionID != nil {
		t.Fatalf("employee role = %s position = %v", employee.RoleID, employee.PositionID)
	}
	if !f.allowed(t, user.ID, "shift-management", "read") {
		t.Fatal("hired employee has no access")
	}
	var balances int64
	must(t, f.db.Model(&models.LeaveBalance{}).Where("employee_id = ?", employee.ID).Count(&balances).Error)
	if balances != 1 {
		t.Fatalf("leave balances = %d, want 1", balances)
	}
	if err := approve(f.staffRole.ID.String()); err == nil {
		t.Fatal("approved the same applicant twice")
	}
}

func TestApplicantApprovalCannotEscalate(t *testing.T) {
	f := newDomainFixture(t)
	applicant := f.applicant(t, "boss@example.com")
	service := NewApplicantManagementService(f.db, f.enforcer)
	must(t, f.db.Model(&models.Position{}).Where("id = ?", f.position.ID).Update("is_managerial", true).Error)
	must(t, f.db.Model(&models.Employee{}).Where("id = ?", f.hr.ID).Update("position_id", f.position.ID).Error)

	_, err := service.UpdateApplicantStatus(context.Background(), applicant.ID, f.company, f.hr.UserID,
		&dto.ApprovalApplicantRequest{Status: "approved", RoleID: f.adminRole.ID.String()}, "ip")
	if !errors.Is(err, ErrPrivilegeEscalation) {
		t.Fatalf("error = %v, want ErrPrivilegeEscalation", err)
	}
}

// ---------- employee data (T-16, T-20) ----------

func TestCreatedEmployeeGetsLeaveBalance(t *testing.T) {
	f := newDomainFixture(t)

	created, err := f.employees.CreateEmployee(f.admin.UserID, f.company, f.newEmployee("leave@example.com", f.staffRole.ID), "ip")
	must(t, err)

	var balance models.LeaveBalance
	must(t, f.db.First(&balance, "employee_id = ?", created.ID).Error)
	if balance.MaxQuantity != 12 || balance.Year != time.Now().Year() {
		t.Fatalf("balance = %+v", balance)
	}
}

func TestEmptyIdentityNumbersAreStoredAsNull(t *testing.T) {
	f := newDomainFixture(t)
	empty := ""
	request := f.newEmployee("empty@example.com", f.staffRole.ID)
	request.IDCardNumber = &empty

	created, err := f.employees.CreateEmployee(f.admin.UserID, f.company, request, "ip")
	must(t, err)

	var stored int64
	must(t, f.db.Model(&models.Employee{}).Where("id = ? AND id_card_number IS NULL", created.ID).Count(&stored).Error)
	if stored != 1 {
		t.Fatal("empty ID card number was not stored as NULL")
	}
}

func TestExportWritesValuesNotPointers(t *testing.T) {
	f := newDomainFixture(t)
	salary, bank := 5000000.0, "1234567890"
	must(t, f.db.Model(&models.Employee{}).Where("id = ?", f.staff.ID).
		Updates(map[string]any{"basic_salary": salary, "bank_account_number": bank}).Error)

	buffer, err := f.employees.ExportEmployees(context.Background(), f.company)
	must(t, err)
	file, err := excelize.OpenReader(bytes.NewReader(buffer.Bytes()))
	must(t, err)
	rows, err := file.GetRows(file.GetSheetList()[0])
	must(t, err)

	var all []string
	for _, row := range rows {
		all = append(all, row...)
	}
	text := strings.Join(all, "|")
	if strings.Contains(text, "0xc") || strings.Contains(text, "<nil>") {
		t.Fatalf("export contains pointers: %s", text)
	}
	if !strings.Contains(text, bank) || !strings.Contains(text, "5000000") {
		t.Fatalf("export is missing values: %s", text)
	}
}

// ---------- uploads (T-14) ----------

func TestUploadsRejectDangerousContent(t *testing.T) {
	storage := useFakeStorage(t)
	for name, content := range map[string]string{
		"page.html": "<!DOCTYPE html><script>alert(1)</script>",
		"fake.pdf":  "<html><body>not a pdf</body></html>",
		"icon.svg":  `<svg xmlns="http://www.w3.org/2000/svg"><script/></svg>`,
	} {
		_, err := utils.UploadFileToMinio(context.Background(), fileWithContent(t, name, []byte(content)), "x/"+name)
		if !errors.Is(err, utils.ErrInvalidUpload) {
			t.Errorf("%s: error = %v, want ErrInvalidUpload", name, err)
		}
	}
	big := append([]byte("%PDF-1.4\n"), make([]byte, utils.MaxUploadBytes)...)
	if _, err := utils.UploadFileToMinio(context.Background(), fileWithContent(t, "big.pdf", big), "x/big"); !errors.Is(err, utils.ErrInvalidUpload) {
		t.Errorf("big file: error = %v, want ErrInvalidUpload", err)
	}
	if len(storage.puts) != 0 {
		t.Fatalf("rejected files were stored: %v", storage.puts)
	}

	result, err := utils.UploadFileToMinio(context.Background(), testFile(t, "ok.pdf"), "x/ok")
	must(t, err)
	if result.ContentType != "application/pdf" {
		t.Fatalf("content type = %q, want the detected type", result.ContentType)
	}
}

func TestFailedApplicationRemovesUploadedFiles(t *testing.T) {
	f := newDomainFixture(t)
	storage := useFakeStorage(t)
	job := f.vacancy(t, time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	must(t, f.db.Exec("DROP TABLE applicants").Error)

	_, err := NewApplicantService(f.db).CreateApplicant(&dto.ApplicantRequest{
		BirthDate: "2000-01-01", CVFile: testFile(t, "cv.pdf"), CertificateFile: testFile(t, "c.pdf"),
	}, job.ID, f.company, "ip")

	if err == nil {
		t.Fatal("expected a database error")
	}
	if len(storage.puts) != 2 || len(storage.deletes) != 2 {
		t.Fatalf("puts = %v deletes = %v", storage.puts, storage.deletes)
	}
}

// ---------- leave (T-21, T-22, T-23) ----------

func (f *rbacFixture) pendingLeave(t *testing.T, employee models.Employee, balance models.LeaveBalance, start, end time.Time) models.WorkLeave {
	t.Helper()
	leave := models.WorkLeave{ID: uuid.New(), CompanyProfileID: f.company, EmployeeID: employee.ID, LeaveBalanceID: balance.ID,
		StartDate: start, EndDate: end, TotalDay: int(end.Sub(start).Hours()/24) + 1, Status: "Pending"}
	must(t, f.db.Create(&leave).Error)
	return leave
}

func day(month time.Month, d int) time.Time { return time.Date(2027, month, d, 0, 0, 0, 0, time.UTC) }

func TestLeaveApprovalDeductsOnlyOnce(t *testing.T) {
	f := newDomainFixture(t)
	balance := f.leaveBalance(t, f.staff, 2027, 12, 0)
	leave := f.pendingLeave(t, f.staff, balance, day(time.March, 1), day(time.March, 3))
	service := NewWorkLeaveManagementService(f.db, nil)
	decide := func(status string) error {
		_, err := service.ApproveWorkLeave(f.admin.UserID, f.admin.ID, f.company, leave.ID,
			dto.ApproveWorkLeaveRequest{Status: status, ReasonRejection: "no"}, "ip")
		return err
	}

	// The founder has no position; this used to be swallowed as a nil result.
	must(t, decide("approved"))
	if used := f.usedDays(t, balance.ID); used != 3 {
		t.Fatalf("used = %d, want 3", used)
	}
	for _, status := range []string{"approved", "rejected"} {
		if err := decide(status); !errors.Is(err, ErrLeaveNotPending) {
			t.Fatalf("%s again error = %v, want ErrLeaveNotPending", status, err)
		}
	}
	if used := f.usedDays(t, balance.ID); used != 3 {
		t.Fatalf("used = %d after repeats, want 3", used)
	}
}

func TestLeaveApprovalAuthority(t *testing.T) {
	f := newDomainFixture(t)
	balance := f.leaveBalance(t, f.staff, 2027, 12, 0)
	leave := f.pendingLeave(t, f.staff, balance, day(time.March, 1), day(time.March, 1))
	service := NewWorkLeaveManagementService(f.db, nil)

	_, err := service.ApproveWorkLeave(f.hr.UserID, f.hr.ID, f.company, leave.ID, dto.ApproveWorkLeaveRequest{Status: "approved"}, "ip")
	if !errors.Is(err, ErrInsufficientAuthority) {
		t.Fatalf("no position error = %v, want ErrInsufficientAuthority", err)
	}
	_, err = service.ApproveWorkLeave(f.staff.UserID, f.staff.ID, f.company, leave.ID, dto.ApproveWorkLeaveRequest{Status: "approved"}, "ip")
	if !errors.Is(err, ErrSelfApproval) {
		t.Fatalf("self error = %v, want ErrSelfApproval", err)
	}
}

func TestLeaveRequestRejectsOverlapAndOverbooking(t *testing.T) {
	f := newDomainFixture(t)
	f.leaveBalance(t, f.staff, 2027, 5, 0)
	service := NewWorkLeaveService(f.db, nil)
	location := jakarta(t)
	request := func(from, to int) (*dto.WorkLeavePayload, error) {
		return service.CreateWorkLeave(context.Background(), f.staff.UserID, f.staff.ID, f.company, dto.CreateWorkLeaveRequest{
			LeaveType: "annual", Reason: "r",
			StartDate: time.Date(2027, time.March, from, 23, 0, 0, 0, location),
			EndDate:   time.Date(2027, time.March, to, 1, 0, 0, 0, location),
		}, "ip")
	}

	created, err := request(1, 3)
	must(t, err)
	if created.TotalDay != 3 {
		t.Fatalf("total days = %d, want 3 calendar days", created.TotalDay)
	}
	if _, err := request(3, 3); !errors.Is(err, ErrLeaveOverlap) {
		t.Fatalf("overlap error = %v, want ErrLeaveOverlap", err)
	}
	// 3 pending + 3 more exceeds a quota of 5.
	if _, err := request(10, 12); !errors.Is(err, ErrLeaveQuotaExceeded) {
		t.Fatalf("overbooking error = %v, want ErrLeaveQuotaExceeded", err)
	}
	_, err = request(10, 11)
	must(t, err)
}

// ---------- attendance and shifts (T-24 .. T-29) ----------

const officeLat, officeLon = -6.2000, 106.8000

func (f *rbacFixture) shift(t *testing.T, name, from, to string, assignTo models.Employee) models.Shift {
	t.Helper()
	location := jakarta(t)
	parse := func(clock string) time.Time {
		value, err := time.ParseInLocation("2006-01-02 15:04", "2027-03-01 "+clock, location)
		must(t, err)
		return value
	}
	shift := models.Shift{ID: uuid.New(), CompanyProfileID: f.company, ShiftName: name, IsActive: true,
		DateStart: day(time.March, 1), DateEnd: day(time.March, 31), ShiftStartTime: parse(from), ShiftEndTime: parse(to)}
	must(t, f.db.Omit("WorkDays").Create(&shift).Error)
	// Monday only. 1 March 2027 is a Monday.
	monday := models.WorkDay{ID: uuid.New(), CompanyProfileID: f.company, Name: "Senin"}
	must(t, f.db.Omit("Shifts").Create(&monday).Error)
	must(t, f.db.Exec("INSERT INTO shift_work_days VALUES (?, ?)", shift.ID.String(), monday.ID.String()).Error)
	must(t, f.db.Create(&models.ShiftAssignment{ID: uuid.New(), EmployeeID: assignTo.ID, ShiftID: shift.ID, CompanyProfileID: f.company, IsActive: true}).Error)
	return shift
}

func newAttendanceFixture(t *testing.T) (*rbacFixture, *AttendanceService, func(d, hour, minute int)) {
	t.Helper()
	f := newDomainFixture(t)
	lat, lon := officeLat, officeLon
	must(t, f.db.Create(&models.AttendanceRule{ID: uuid.New(), CompanyProfileID: f.company,
		OfficeLatitude: &lat, OfficeLongitude: &lon, RadiusMeters: 100, MaxLateMinutes: 10}).Error)
	service := NewAttendanceService(f.db, nil).(*AttendanceService)
	location := jakarta(t)
	at := func(d, hour, minute int) {
		service.Now = func() time.Time { return time.Date(2027, time.March, d, hour, minute, 0, 0, location) }
	}
	return f, service, at
}

func attendanceAt(shift models.Shift, lat, lon float64) dto.AttendanceRequest {
	return dto.AttendanceRequest{ShiftID: shift.ID.String(), Latitude: &lat, Longitude: &lon}
}

func TestCheckInEnforcesGeofenceTimeAndWorkDay(t *testing.T) {
	f, service, at := newAttendanceFixture(t)
	shift := f.shift(t, "Day", "08:00", "17:00", f.staff)
	checkIn := func(request dto.AttendanceRequest) (*dto.AttendanceInfo, error) {
		return service.CheckInAttendance(f.staff.UserID, f.staff.ID, f.company, request)
	}
	office := attendanceAt(shift, officeLat, officeLon)

	at(1, 8, 0)
	if _, err := checkIn(dto.AttendanceRequest{ShiftID: shift.ID.String()}); !errors.Is(err, ErrLocationRequired) {
		t.Fatalf("missing location error = %v", err)
	}
	if _, err := checkIn(attendanceAt(shift, officeLat+0.1, officeLon)); !errors.Is(err, ErrOutsideOffice) {
		t.Fatalf("outside error = %v", err)
	}
	for _, moment := range [][3]int{{1, 5, 0}, {1, 17, 30}, {2, 8, 0}} { // too early, over, Tuesday
		at(moment[0], moment[1], moment[2])
		if _, err := checkIn(office); err == nil {
			t.Fatalf("check-in accepted at %v", moment)
		}
	}

	// 06:45 on the first day of the period used to be rejected (UTC truncation).
	at(1, 6, 45)
	info, err := checkIn(office)
	must(t, err)
	if info.CheckInNote == nil || *info.CheckInNote != "tepat waktu" {
		t.Fatalf("note = %v", info.CheckInNote)
	}
	if _, err := checkIn(office); err == nil {
		t.Fatal("double check-in accepted")
	}

	at(1, 16, 30)
	if _, err := service.CheckOutAttendance(f.staff.UserID, f.staff.ID, f.company, attendanceAt(shift, officeLat+0.1, officeLon)); !errors.Is(err, ErrOutsideOffice) {
		t.Fatalf("outside check-out error = %v", err)
	}
	// Losing the assignment during the day must not block check-out.
	must(t, f.db.Model(&models.ShiftAssignment{}).Where("employee_id = ?", f.staff.ID).Update("is_active", false).Error)
	out, err := service.CheckOutAttendance(f.staff.UserID, f.staff.ID, f.company, office)
	must(t, err)
	if out.CheckOutNote == nil || *out.CheckOutNote != "pulang lebih awal 30 menit" {
		t.Fatalf("check-out note = %v", out.CheckOutNote)
	}
	if _, err := service.CheckOutAttendance(f.staff.UserID, f.staff.ID, f.company, office); err == nil {
		t.Fatal("double check-out accepted")
	}
}

func TestOvernightShift(t *testing.T) {
	f, service, at := newAttendanceFixture(t)
	shift := f.shift(t, "Night", "22:00", "06:00", f.staff)
	office := attendanceAt(shift, officeLat, officeLon)

	at(2, 0, 30) // Tuesday, but part of Monday's shift
	info, err := service.CheckInAttendance(f.staff.UserID, f.staff.ID, f.company, office)
	must(t, err)
	if info.CheckInNote == nil || *info.CheckInNote != "terlambat 150 menit" {
		t.Fatalf("check-in note = %v", info.CheckInNote)
	}

	at(2, 6, 0)
	active, err := service.GetEmployeeActiveShift(f.staff.UserID, f.staff.ID, f.company)
	must(t, err)
	_ = active
	out, err := service.CheckOutAttendance(f.staff.UserID, f.staff.ID, f.company, office)
	must(t, err)
	if out.CheckOutNote == nil || *out.CheckOutNote != "tepat waktu" {
		t.Fatalf("check-out note = %v", out.CheckOutNote)
	}
}

func TestShiftAssignmentKeepsOneActiveShift(t *testing.T) {
	f := newDomainFixture(t)
	first := f.shift(t, "First", "08:00", "17:00", f.staff)
	second := f.shift(t, "Second", "09:00", "18:00", f.hr)
	service := NewAssignShiftService(f.db)
	activeShifts := func() []models.ShiftAssignment {
		var assignments []models.ShiftAssignment
		must(t, f.db.Where("employee_id = ? AND is_active = ?", f.staff.ID, true).Find(&assignments).Error)
		return assignments
	}

	_, err := service.AssignShiftToEmployees(context.Background(), f.admin.UserID, f.company,
		dto.AssignShiftRequest{ShiftID: second.ID.String(), EmployeeIDs: []string{f.staff.ID.String()}}, "ip")
	must(t, err)
	if active := activeShifts(); len(active) != 1 || active[0].ShiftID != second.ID {
		t.Fatalf("active assignments = %+v", active)
	}
	var employee models.Employee
	must(t, f.db.First(&employee, "id = ?", f.staff.ID).Error)
	if employee.ShiftID == nil || *employee.ShiftID != second.ID {
		t.Fatalf("employee.shift_id = %v", employee.ShiftID)
	}

	// Removing from a shift the employee is not on must not touch the active one.
	_, err = service.RemoveEmployeeFromShift(context.Background(), f.admin.UserID, f.company,
		dto.RemoveShiftRequest{ShiftID: first.ID.String(), EmployeeIDs: []string{f.staff.ID.String()}}, "ip")
	must(t, err)
	if active := activeShifts(); len(active) != 1 {
		t.Fatalf("wrong shift removed: %+v", active)
	}
}

// ---------- work plans (T-30) ----------

func TestWorkTasksFollowPlanAccess(t *testing.T) {
	f := newDomainFixture(t)
	must(t, f.db.Model(&models.Employee{}).Where("id = ?", f.staff.ID).Update("department_id", f.department.ID).Error)
	service := NewWorkPlanAndWorkTaskService(f.db)
	plan := models.WorkPlan{ID: uuid.New(), CompanyProfileID: f.company, CreatedByID: f.admin.ID, Name: "Secret", Status: "to do"}
	must(t, f.db.Omit("CompanyProfile", "CreatedBy").Create(&plan).Error)

	owner := f.admin.UserID
	task, err := service.CreateWorkTask(owner, owner, f.company, plan.ID,
		dto.WorkTaskRequest{Name: "t", AssignedTo: []string{f.staff.ID.String()}}, "ip")
	must(t, err)
	taskID := uuid.MustParse(task.ID)
	assignees := func() int64 {
		var count int64
		must(t, f.db.Table("work_task_assignees").Where("work_task_id = ?", task.ID).Count(&count).Error)
		return count
	}

	outsider := f.staff.UserID // not in a department of this plan
	attempts := map[string]func() error{
		"create": func() error {
			_, err := service.CreateWorkTask(outsider, outsider, f.company, plan.ID, dto.WorkTaskRequest{Name: "x"}, "ip")
			return err
		},
		"list": func() error {
			_, err := service.DataWorkTask(context.Background(), outsider, f.company, plan.ID)
			return err
		},
		"detail": func() error {
			_, err := service.DetailWorkTask(context.Background(), outsider, f.company, plan.ID, taskID)
			return err
		},
		"delete": func() error { return service.DeleteWorkTask(outsider, f.company, plan.ID, taskID, "ip") },
	}
	for name, attempt := range attempts {
		if err := attempt(); !errors.Is(err, ErrPlanAccessDenied) {
			t.Errorf("%s: error = %v, want ErrPlanAccessDenied", name, err)
		}
	}

	_, err = service.UpdateWorkTask(owner, owner, f.company, plan.ID, taskID, dto.WorkTaskRequest{Status: "done"}, "ip")
	must(t, err)
	if assignees() != 1 {
		t.Fatal("update without assignedTo removed the assignees")
	}
	_, err = service.UpdateWorkTask(owner, owner, f.company, plan.ID, taskID, dto.WorkTaskRequest{AssignedTo: []string{}}, "ip")
	must(t, err)
	if assignees() != 0 {
		t.Fatal("an explicit empty list must clear the assignees")
	}
}
