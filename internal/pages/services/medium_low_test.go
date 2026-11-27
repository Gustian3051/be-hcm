package services

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"humadify/config"
	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"

	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"
)

// ---------- authentication (S-03, R-02) ----------

func TestRefreshTokenRotates(t *testing.T) {
	f := newLoginFixture(t)
	challengeID := f.challenge(t)
	login, err := f.service.VerifyOTP(challengeID, f.otp(t), "ip")
	must(t, err)

	refreshed, err := f.service.Refresh(t.Context(), login.RefreshToken)
	must(t, err)
	if refreshed.AccessToken == "" || refreshed.RefreshToken == "" || refreshed.RefreshToken == login.RefreshToken {
		t.Fatalf("refresh response = %+v", refreshed)
	}
	if _, err := f.service.Refresh(t.Context(), login.RefreshToken); !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("reuse error = %v, want ErrInvalidRefreshToken", err)
	}
	if _, err := f.service.Refresh(t.Context(), login.AccessToken); !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("access token error = %v, want ErrInvalidRefreshToken", err)
	}
	must(t, utils.RevokeUserSessions(t.Context(), f.redis, f.userID.String()))
	if _, err := f.service.Refresh(t.Context(), refreshed.RefreshToken); !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("revoked error = %v, want ErrInvalidRefreshToken", err)
	}
}

func TestPasswordResetRevokesSessions(t *testing.T) {
	service, client, userID := newForgotPasswordFixture(t)
	token, err := utils.GenerateResetPasswordToken(userID.String(), resetEmail)
	must(t, err)
	must(t, service.DB.Exec("ALTER TABLE users ADD COLUMN password text").Error)
	must(t, service.DB.Exec("ALTER TABLE users ADD COLUMN updated_at datetime").Error)

	_, err = service.ResetPassword(t.Context(), token, dto.ResetPasswordRequest{NewPassword: "new-password", ConfirmPassword: "new-password"}, "ip")
	must(t, err)

	revoked, err := utils.IsSessionRevoked(t.Context(), client, userID.String(), time.Now().Add(-time.Minute))
	must(t, err)
	if !revoked {
		t.Fatal("old sessions survive a password reset")
	}
}

func TestLoginFailuresLookAlike(t *testing.T) {
	f := newLoginFixture(t)
	_, wrongPassword := f.login(t, "nope")
	_, unknownEmail := f.service.LoginManual(dto.LoginRequest{Email: "ghost@example.com", Password: "nope"}, "ip")
	for _, err := range []error{wrongPassword, unknownEmail} {
		if !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("error = %v, want ErrInvalidCredentials", err)
		}
	}
}

func TestForgotPasswordDoesNotRevealUnknownEmail(t *testing.T) {
	service, _, _ := newForgotPasswordFixture(t)

	response, err := service.RequestForgotPassword(t.Context(), dto.ForgotPasswordRequest{Email: "ghost@example.com"}, "ip")
	must(t, err)
	if response.UserID == uuid.Nil {
		t.Fatal("response differs from a known email")
	}
}

// ---------- leave (S-07, S-08, R-16) ----------

func TestLeaveCannotCrossYears(t *testing.T) {
	f := newDomainFixture(t)
	f.leaveBalance(t, f.staff, 2027, 12, 0)

	_, err := NewWorkLeaveService(f.db, nil).CreateWorkLeave(context.Background(), f.staff.UserID, f.staff.ID, f.company,
		dto.CreateWorkLeaveRequest{LeaveType: "annual", Reason: "r",
			StartDate: time.Date(2027, 12, 30, 12, 0, 0, 0, time.UTC), EndDate: time.Date(2028, 1, 2, 12, 0, 0, 0, time.UTC)}, "ip")

	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("error = %v, want ErrInvalidInput", err)
	}
}

func TestFinishedLeavesAreCompleted(t *testing.T) {
	f := newDomainFixture(t)
	balance := f.leaveBalance(t, f.staff, 2027, 12, 0)
	today := dateOnly(time.Now())
	finished := f.pendingLeave(t, f.staff, balance, today.AddDate(0, 0, -3), today.AddDate(0, 0, -1))
	running := f.pendingLeave(t, f.staff, balance, today.AddDate(0, 0, -1), today)
	must(t, f.db.Model(&models.WorkLeave{}).Where("1 = 1").Update("status", "approved").Error)

	must(t, NewWorkLeaveManagementService(f.db, nil).AutoCompleteFinishedLeaves())

	for id, want := range map[uuid.UUID]string{finished.ID: "Completed", running.ID: "approved"} {
		var leave models.WorkLeave
		must(t, f.db.First(&leave, "id = ?", id).Error)
		if leave.Status != want {
			t.Fatalf("status = %q, want %q", leave.Status, want)
		}
	}
}

func TestOwnPendingLeaveCanBeCancelled(t *testing.T) {
	f := newDomainFixture(t)
	balance := f.leaveBalance(t, f.staff, 2027, 12, 0)
	leave := f.pendingLeave(t, f.staff, balance, day(time.March, 1), day(time.March, 1))
	service := NewWorkLeaveService(f.db, nil)

	if err := service.CancelWorkLeave(t.Context(), f.hr.UserID, f.hr.ID, f.company, leave.ID, "ip"); err == nil {
		t.Fatal("cancelled somebody else's leave")
	}
	must(t, service.CancelWorkLeave(t.Context(), f.staff.UserID, f.staff.ID, f.company, leave.ID, "ip"))
	if err := service.CancelWorkLeave(t.Context(), f.staff.UserID, f.staff.ID, f.company, leave.ID, "ip"); !errors.Is(err, ErrLeaveNotPending) {
		t.Fatalf("second cancel error = %v", err)
	}
}

// ---------- shifts and attendance rules (S-09 .. S-11, R-12, R-13) ----------

func TestShiftRejectsBadInputAndForeignReferences(t *testing.T) {
	f := newDomainFixture(t)
	createModelTables(t, f.db, &models.RollingShiftRule{}, &models.RollingShiftPattern{})
	service := NewShiftService(f.db)
	monday := models.WorkDay{ID: uuid.New(), CompanyProfileID: f.company, Name: "Senin"}
	foreignDay := models.WorkDay{ID: uuid.New(), CompanyProfileID: f.otherCompany, Name: "Senin"}
	must(t, f.db.Omit("Shifts").Create(&monday).Error)
	must(t, f.db.Omit("Shifts").Create(&foreignDay).Error)
	request := dto.ShiftRequest{ShiftName: "S", DateStart: "2027-03-01", DateEnd: "2027-03-31",
		ShiftStartTime: "08:00", ShiftEndTime: "17:00", WorkDayIDs: []string{monday.ID.String()}}
	create := func(r dto.ShiftRequest) (*dto.ShiftInfo, error) {
		return service.CreateShift(t.Context(), f.admin.UserID, f.company, r, "ip")
	}

	reversed := request
	reversed.DateEnd = "2027-02-01"
	if _, err := create(reversed); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("reversed dates error = %v", err)
	}
	foreign := request
	foreign.WorkDayIDs = []string{foreignDay.ID.String()}
	if _, err := create(foreign); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("foreign work day error = %v", err)
	}

	created, err := create(request) // isActive false
	must(t, err)
	var shift models.Shift
	must(t, f.db.First(&shift, "id = ?", created.ID).Error)
	if shift.IsActive {
		t.Fatal("inactive shift stored as active")
	}

	rule := dto.RollingShiftRuleRequest{Period: "weekly", StartDate: day(time.March, 1),
		DepartmentIDs: []string{f.foreignDepartment.ID.String()}, Patterns: []dto.RollingShiftPatternRequest{{Order: 1, ShiftName: "x"}}}
	if _, err := service.CreateRollingShiftRule(f.admin.UserID, f.company, rule, "ip"); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("foreign department error = %v", err)
	}
	rule.DepartmentIDs = []string{f.department.ID.String()}
	stored, err := service.CreateRollingShiftRule(f.admin.UserID, f.company, rule, "ip")
	must(t, err)
	var pattern models.RollingShiftPattern
	must(t, f.db.First(&pattern).Error)
	if stored.Patterns[0].ID != pattern.ID.String() || len(stored.Departments) != 1 {
		t.Fatalf("response does not match stored data: %+v", stored)
	}
}

func TestShiftWithAttendanceIsDeactivatedNotDeleted(t *testing.T) {
	f := newDomainFixture(t)
	createModelTables(t, f.db, &models.RollingShiftRule{}, &models.RollingShiftPattern{})
	shift := f.shift(t, "Used", "08:00", "17:00", f.staff)
	must(t, f.db.Create(&models.Attendance{ID: uuid.New(), EmployeeID: f.staff.ID, ShiftID: shift.ID, CompanyProfileID: f.company, Date: day(time.March, 1)}).Error)

	must(t, NewShiftService(f.db).DeleteShift(f.admin.UserID, f.company, shift.ID, "ip"))

	var stored models.Shift
	must(t, f.db.First(&stored, "id = ?", shift.ID).Error)
	if stored.IsActive {
		t.Fatal("shift is still active")
	}
}

func TestAttendanceRuleAcceptsZeroTolerance(t *testing.T) {
	f := newDomainFixture(t)
	zero, radius := 0, 50
	service := NewAttendanceRuleService(f.db)

	_, err := service.CreateAttendanceRule(f.admin.UserID, f.company, "ip",
		dto.AttendanceRuleRequest{RadiusMeters: &radius, MaxLateMinutes: &zero, MaxLateCheckIn: &zero, MaxLateCheckOut: &zero})
	must(t, err)

	var rule models.AttendanceRule
	must(t, f.db.First(&rule, "company_profile_id = ?", f.company).Error)
	if rule.MaxLateMinutes != 0 {
		t.Fatalf("max late = %d, want 0", rule.MaxLateMinutes)
	}
}

// ---------- employees (S-15, S-16, S-18, S-19) ----------

func TestEmployeeEmailIsNormalized(t *testing.T) {
	f := newDomainFixture(t)

	created, err := f.employees.CreateEmployee(f.admin.UserID, f.company, f.newEmployee("  Mixed@Example.COM ", f.staffRole.ID), "ip")
	must(t, err)
	if created.Email != "mixed@example.com" {
		t.Fatalf("email = %q", created.Email)
	}
	updated, err := f.employees.UpdateEmployee(f.admin.UserID, uuid.MustParse(created.ID), f.company, dto.EmployeeRequest{Email: "NEW@Example.com"}, "ip")
	must(t, err)
	if updated.Email != "new@example.com" {
		t.Fatalf("email = %q", updated.Email)
	}
}

func spreadsheet(t *testing.T, rows ...[]any) *bytes.Reader {
	t.Helper()
	file := excelize.NewFile()
	defer file.Close()
	for index, row := range append([][]any{{"Email", "ID", "Name", "Department", "Position", "Role", "Status", "Joined"}}, rows...) {
		cell, _ := excelize.CoordinatesToCellName(1, index+1)
		must(t, file.SetSheetRow("Sheet1", cell, &row))
	}
	buffer, err := file.WriteToBuffer()
	must(t, err)
	return bytes.NewReader(buffer.Bytes())
}

type memoryFile struct{ *bytes.Reader }

func (memoryFile) Close() error { return nil }

func TestImportReportsFailedRows(t *testing.T) {
	f := newDomainFixture(t)

	result, err := f.employees.ImportEmployees(f.admin.UserID, f.company, "ip", memoryFile{spreadsheet(t,
		[]any{"ok@example.com", "", "Good Row", "Ops", "Officer", "Staff"}, // trailing cells empty
		[]any{"bad@example.com", "", "Bad Row", "Nowhere", "Officer", "Staff"},
	)})
	must(t, err)
	if len(result.Data) != 1 || len(result.Errors) != 1 || !strings.Contains(result.Errors[0], "Row 3") {
		t.Fatalf("result = %+v", result)
	}

	rows := make([][]any, MaxImportRows+1)
	for index := range rows {
		rows[index] = []any{"x@example.com"}
	}
	if _, err := f.employees.ImportEmployees(f.admin.UserID, f.company, "ip", memoryFile{spreadsheet(t, rows...)}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("too many rows error = %v", err)
	}
}

func TestDeletingEmployeeKeepsTheirWorkPlans(t *testing.T) {
	f := newDomainFixture(t)
	plan := models.WorkPlan{ID: uuid.New(), CompanyProfileID: f.company, CreatedByID: f.staff.ID, Name: "Team plan", Status: "to do"}
	must(t, f.db.Omit("CompanyProfile", "CreatedBy").Create(&plan).Error)

	must(t, f.employees.DeleteEmployee(f.admin.UserID, f.staff.ID, f.company, "ip"))

	var stored models.WorkPlan
	must(t, f.db.First(&stored, "id = ?", plan.ID).Error)
	if stored.CreatedByID != f.admin.ID {
		t.Fatal("work plan was not handed over")
	}
}

func TestEmployeeWithoutUserDoesNotPanic(t *testing.T) {
	f := newDomainFixture(t)
	must(t, f.db.Exec("DELETE FROM users WHERE id = ?", f.staff.UserID.String()).Error)

	_, err := f.employees.DetailEmployee(t.Context(), f.staff.ID, f.company)
	must(t, err)
}

// ---------- positions, vacancies, company, plans (S-09, S-20 .. S-22, R-11, R-15, R-16) ----------

func TestPositionCreateIsValidated(t *testing.T) {
	f := newDomainFixture(t)
	service := NewPositionService(f.db)
	for name, request := range map[string]dto.PositionRequest{
		"no name":        {DepartmentID: f.department.ID.String(), Level: 1},
		"level too high": {DepartmentID: f.department.ID.String(), Name: "x", Level: 99},
		"junior manager": {DepartmentID: f.department.ID.String(), Name: "y", Level: 1, IsManagerial: true},
	} {
		if _, err := service.CreatePosition(t.Context(), f.company, request); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestDeletingVacancyKeepsApplicants(t *testing.T) {
	f := newDomainFixture(t)
	applicant := f.applicant(t, "keep@example.com")

	must(t, NewJobVacancyManagementService(f.db).DeleteJobVacancy(f.admin.UserID, f.admin.ID, f.company, applicant.JobVacancyID, "ip"))

	var job models.JobVacancy
	must(t, f.db.First(&job, "id = ?", applicant.JobVacancyID).Error)
	if job.ClosedDate.After(time.Now()) {
		t.Fatal("archived vacancy is still open")
	}
}

func TestVacancyDatesUseLocalDayAndOrder(t *testing.T) {
	published, closed, err := vacancyDates("2027-03-01", "2027-03-02")
	must(t, err)
	location := jakarta(t)
	if !published.Equal(time.Date(2027, 3, 1, 0, 0, 0, 0, location)) || closed.In(location).Day() != 2 || closed.In(location).Hour() != 23 {
		t.Fatalf("published = %v closed = %v", published, closed)
	}
	if _, _, err := vacancyDates("2027-03-05", "2027-03-01"); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("reversed error = %v", err)
	}
}

func TestCompanyRenameRejectsTakenNameAndKeepsOldPicture(t *testing.T) {
	f := newDomainFixture(t)
	createModelTables(t, f.db, &models.CompanyPackageHistory{}, &models.Package{})
	storage := useFakeStorage(t)
	must(t, f.db.Create(&models.CompanyProfile{ID: f.otherCompany, Name: "Taken"}).Error)
	must(t, f.db.Model(&models.CompanyProfile{}).Where("id = ?", f.company).Update("picture", "old-object").Error)
	service := NewCompanyProfileService(f.db, nil)
	update := func(name string) error {
		_, err := service.GeneralInformation(t.Context(), f.admin.UserID, f.company,
			&dto.GeneralInformationUpdate{Name: name, Picture: testFile(t, "p.pdf")}, "ip")
		return err
	}

	if err := update("taken"); !errors.Is(err, utils.ErrCompanyNameTaken) {
		t.Fatalf("error = %v, want ErrCompanyNameTaken", err)
	}
	must(t, f.db.Exec("DROP TABLE log_actions").Error)
	if err := update("Fine"); err == nil {
		t.Fatal("expected a database error")
	}
	for _, key := range storage.deletes {
		if key == "old-object" {
			t.Fatal("old picture removed although the update failed")
		}
	}
}

func TestLoginCompanyInfoIncludesPackageName(t *testing.T) {
	f := newDomainFixture(t)
	createModelTables(t, f.db, &models.CompanyPackageHistory{}, &models.Package{})
	basic := models.Package{ID: uuid.New(), Name: "Basic"}
	must(t, f.db.Create(&basic).Error)
	must(t, f.db.Create(&models.CompanyPackageHistory{ID: uuid.New(), CompanyProfileID: f.company, PackageID: basic.ID, IsActive: true, StartDate: time.Now()}).Error)

	info, err := NewCompanyProfileService(f.db, &config.Cfg).GetCompanyForUser(t.Context(), &models.User{CompanyProfileID: &f.company})
	must(t, err)
	if info.PackageName != "Basic" {
		t.Fatalf("package name = %q", info.PackageName)
	}
}

func TestWorkPlanValidatesInput(t *testing.T) {
	f := newDomainFixture(t)
	service := NewWorkPlanAndWorkTaskService(f.db)
	valid := dto.WorkPlanRequest{Name: "p", StartDate: "2027-03-01", EndDate: "2027-03-02"}
	for name, change := range map[string]func(*dto.WorkPlanRequest){
		"no name":            func(r *dto.WorkPlanRequest) { r.Name = " " },
		"reversed dates":     func(r *dto.WorkPlanRequest) { r.EndDate = "2027-02-01" },
		"unknown department": func(r *dto.WorkPlanRequest) { r.Department = []string{f.department.ID.String(), uuid.NewString()} },
	} {
		request := valid
		change(&request)
		if _, err := service.CreateWorkPlan(f.admin.UserID, f.admin.ID, f.company, request, "ip"); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("%s: error = %v, want ErrInvalidInput", name, err)
		}
	}
}

// ---------- pagination (R-09) ----------

func TestListsCanBePaginated(t *testing.T) {
	f := newDomainFixture(t)
	ctx := utils.WithPage(t.Context(), 2, 1)

	page, err := f.employees.DataEmployee(ctx, f.admin.UserID, f.company)
	must(t, err)
	if len(page.Data) != 2 || page.Count != 3 {
		t.Fatalf("rows = %d count = %d, want 2 of 3", len(page.Data), page.Count)
	}
	all, err := f.employees.DataEmployee(t.Context(), f.admin.UserID, f.company)
	must(t, err)
	if len(all.Data) != 3 {
		t.Fatalf("without parameters rows = %d, want all", len(all.Data))
	}
}

// Postgres rejects deleting an employee while a leave balance still points at it.
func TestDeletingEmployeeRemovesLeaveBalance(t *testing.T) {
	f := newDomainFixture(t)
	balance := f.leaveBalance(t, f.staff, 2027, 12, 0)
	f.pendingLeave(t, f.staff, balance, day(time.March, 1), day(time.March, 1))

	must(t, f.employees.DeleteEmployee(f.admin.UserID, f.staff.ID, f.company, "ip"))

	for _, model := range []any{&models.WorkLeave{}, &models.LeaveBalance{}} {
		var count int64
		must(t, f.db.Model(model).Where("employee_id = ?", f.staff.ID).Count(&count).Error)
		if count != 0 {
			t.Fatalf("%T rows left behind: %d", model, count)
		}
	}
}
