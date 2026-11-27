package services

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"humadify/config"
	"humadify/database"
	"humadify/internal/dto"
	"humadify/internal/middleware"
	"humadify/internal/models"
	"humadify/internal/utils"

	"github.com/alicebob/miniredis/v2"
	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

// createModelTables builds untyped-enough SQLite tables from the GORM models,
// skipping the Postgres-only defaults and constraints.
func createModelTables(t *testing.T, db *gorm.DB, tables ...any) {
	t.Helper()
	for _, model := range tables {
		statement := &gorm.Statement{DB: db}
		if err := statement.Parse(model); err != nil {
			t.Fatalf("parse model: %v", err)
		}
		var columns []string
		for _, name := range statement.Schema.DBNames {
			kind := "text"
			switch statement.Schema.FieldsByDBName[name].DataType {
			case schema.Time:
				kind = "datetime"
			case schema.Bool:
				kind = "boolean"
			case schema.Int, schema.Uint:
				kind = "integer"
			case schema.Float:
				kind = "real"
			}
			if statement.Schema.FieldsByDBName[name].IndirectFieldType == reflect.TypeOf(time.Time{}) {
				kind = "datetime"
			}
			if name == "id" {
				kind += " primary key"
			}
			columns = append(columns, fmt.Sprintf("%q %s", name, kind))
		}
		query := fmt.Sprintf("CREATE TABLE %q (%s)", statement.Schema.Table, strings.Join(columns, ", "))
		if err := db.Exec(query).Error; err != nil {
			t.Fatalf("create table %s: %v", statement.Schema.Table, err)
		}
	}
}

type rbacFixture struct {
	db       *gorm.DB
	enforcer *casbin.SyncedEnforcer
	redis    *redis.Client

	company, otherCompany                  uuid.UUID
	adminRole, hrRole, staffRole           models.Role
	admin, hr, staff                       models.Employee
	department, foreignDepartment          models.Department
	position                               models.Position
	allPermission, shiftRead, employeeEdit models.Permission

	roles     RolePermissionServiceInterface
	employees EmployeeManagementServiceInterface
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func newRBACFixture(t *testing.T) *rbacFixture {
	t.Helper()
	t.Chdir("../../..") // config/casbin_model.conf is relative to the repository root

	f := &rbacFixture{db: newTestDB(t), company: uuid.New(), otherCompany: uuid.New()}
	createModelTables(t, f.db,
		&models.User{}, &models.CompanyProfile{}, &models.Role{}, &models.Permission{},
		&models.Department{}, &models.Position{}, &models.Employee{}, &models.Shift{},
		&models.ShiftAssignment{}, &models.Attendance{}, &models.WorkLeave{}, &models.LogAction{}, &models.LeaveBalance{}, &models.WorkPlan{}, &models.WorkTask{},
	)
	must(t, f.db.Exec("CREATE TABLE role_permissions (role_id text, permission_id text, PRIMARY KEY (role_id, permission_id))").Error)

	enforcer, err := config.InitCasbin(f.db)
	must(t, err)
	f.enforcer = enforcer

	server := miniredis.RunT(t)
	f.redis = redis.NewClient(&redis.Options{Addr: server.Addr()})
	previousRedis := database.RedisClient
	database.RedisClient = f.redis
	t.Cleanup(func() { database.RedisClient = previousRedis; _ = f.redis.Close() })

	must(t, f.db.Create(&models.CompanyProfile{ID: f.company, Name: "Acme"}).Error)

	permission := func(name, resource, action string) models.Permission {
		p := models.Permission{ID: uuid.New(), CompanyProfileID: f.company, Name: name, Resource: resource, Action: action}
		must(t, f.db.Create(&p).Error)
		return p
	}
	f.allPermission = permission("all:all", "*", "*")
	f.shiftRead = permission("shift-management:read", "shift-management", "read")
	f.employeeEdit = permission("employee-management:update", "employee-management", "update")

	role := func(name string, permissions ...models.Permission) models.Role {
		r := models.Role{ID: uuid.New(), CompanyProfileID: f.company, Name: name}
		must(t, f.db.Create(&r).Error)
		for _, p := range permissions {
			must(t, f.db.Exec("INSERT INTO role_permissions VALUES (?, ?)", r.ID.String(), p.ID.String()).Error)
		}
		return r
	}
	f.adminRole = role("Admin", f.allPermission)
	f.hrRole = role("HR", f.employeeEdit)
	f.staffRole = role("Staff", f.shiftRead)

	f.department = models.Department{ID: uuid.New(), CompanyProfileID: f.company, Name: "Ops"}
	f.foreignDepartment = models.Department{ID: uuid.New(), CompanyProfileID: f.otherCompany, Name: "Foreign"}
	f.position = models.Position{ID: uuid.New(), CompanyProfileID: f.company, DepartmentID: f.department.ID, Name: "Officer"}
	must(t, f.db.Create(&f.department).Error)
	must(t, f.db.Create(&f.foreignDepartment).Error)
	must(t, f.db.Create(&f.position).Error)

	member := func(email string, r models.Role) models.Employee {
		user := models.User{ID: uuid.New(), Email: email, CompanyProfileID: &f.company}
		must(t, f.db.Omit("Employees").Create(&user).Error)
		e := models.Employee{ID: uuid.New(), UserID: user.ID, CompanyProfileID: f.company, RoleID: r.ID, FullName: email}
		must(t, f.db.Create(&e).Error)
		return e
	}
	f.admin = member("admin@example.com", f.adminRole)
	f.hr = member("hr@example.com", f.hrRole)
	f.staff = member("staff@example.com", f.staffRole)

	must(t, utils.SyncAllPolicies(f.db, f.enforcer))
	f.roles = NewRoleAndPermissionService(f.db, f.enforcer)
	f.employees = NewEmployeeManagementService(f.db, f.enforcer)
	return f
}

func (f *rbacFixture) allowed(t *testing.T, userID uuid.UUID, resource, action string) bool {
	t.Helper()
	ok, err := f.enforcer.Enforce("user:"+userID.String(), "company:"+f.company.String(), resource, action)
	must(t, err)
	return ok
}

func (f *rbacFixture) newEmployee(email string, roleID uuid.UUID) dto.EmployeeRequest {
	return dto.EmployeeRequest{
		Email: email, FullName: "New Person", RoleID: roleID.String(),
		DepartmentID: f.department.ID.String(), PositionID: f.position.ID.String(),
	}
}

func roleRequest(name string, permissions ...models.Permission) dto.RolePermissionRequest {
	request := dto.RolePermissionRequest{Name: name}
	for _, p := range permissions {
		request.PermissionsIDs = append(request.PermissionsIDs, p.ID.String())
	}
	return request
}

func TestStartupSyncBackfillsEmployeesAndDropsStaleRules(t *testing.T) {
	f := newRBACFixture(t)
	domain := "company:" + f.company.String()
	_, err := f.enforcer.AddPolicy("role:Staff_"+f.company.String(), domain, "*", "*")
	must(t, err)
	_, err = f.enforcer.AddGroupingPolicy("user:"+f.staff.UserID.String(), "role:Staff_"+f.company.String(), domain)
	must(t, err)

	must(t, utils.SyncAllPolicies(f.db, f.enforcer))
	must(t, f.enforcer.LoadPolicy()) // the stored rules must match too

	if !f.allowed(t, f.staff.UserID, "shift-management", "read") {
		t.Fatal("existing employee has no access after sync")
	}
	if f.allowed(t, f.staff.UserID, "employee-management", "delete") {
		t.Fatal("stale rule still grants access")
	}
}

func TestCreatedEmployeeGetsRolePermissions(t *testing.T) {
	f := newRBACFixture(t)

	created, err := f.employees.CreateEmployee(f.admin.UserID, f.company, f.newEmployee("new@example.com", f.staffRole.ID), "ip")
	must(t, err)

	var employee models.Employee
	must(t, f.db.First(&employee, "id = ?", created.ID).Error)
	if !f.allowed(t, employee.UserID, "shift-management", "read") {
		t.Fatal("new employee is forbidden")
	}
}

func TestRoleChangeIsPersistedAndEnforced(t *testing.T) {
	f := newRBACFixture(t)
	// Preloaded relations used to overwrite the new foreign key on save.
	must(t, f.db.Model(&models.Employee{}).Where("id = ?", f.staff.ID).Update("department_id", f.department.ID).Error)

	_, err := f.employees.UpdateEmployee(f.admin.UserID, f.staff.ID, f.company, dto.EmployeeRequest{RoleID: f.hrRole.ID.String()}, "ip")
	must(t, err)

	var stored models.Employee
	must(t, f.db.First(&stored, "id = ?", f.staff.ID).Error)
	if stored.RoleID != f.hrRole.ID {
		t.Fatalf("stored role = %s, want HR", stored.RoleID)
	}
	if f.allowed(t, f.staff.UserID, "shift-management", "read") {
		t.Fatal("old role still grants access")
	}
	if !f.allowed(t, f.staff.UserID, "employee-management", "update") {
		t.Fatal("new role is not applied")
	}
}

func TestEmployeeManagementCannotEscalate(t *testing.T) {
	f := newRBACFixture(t)
	actor := f.hr.UserID

	cases := map[string]func() error{
		"create admin": func() error {
			_, err := f.employees.CreateEmployee(actor, f.company, f.newEmployee("x@example.com", f.adminRole.ID), "ip")
			return err
		},
		"change admin email": func() error {
			_, err := f.employees.UpdateEmployee(actor, f.admin.ID, f.company, dto.EmployeeRequest{Email: "hr2@example.com"}, "ip")
			return err
		},
		"promote self": func() error {
			_, err := f.employees.UpdateEmployee(actor, f.hr.ID, f.company, dto.EmployeeRequest{RoleID: f.adminRole.ID.String()}, "ip")
			return err
		},
		"delete admin": func() error {
			return f.employees.DeleteEmployee(actor, f.admin.ID, f.company, "ip")
		},
	}
	for name, attempt := range cases {
		t.Run(name, func(t *testing.T) {
			if err := attempt(); !errors.Is(err, ErrPrivilegeEscalation) {
				t.Fatalf("error = %v, want ErrPrivilegeEscalation", err)
			}
		})
	}
}

func TestEmployeeManagementRejectsForeignDepartment(t *testing.T) {
	f := newRBACFixture(t)

	request := f.newEmployee("x@example.com", f.staffRole.ID)
	request.DepartmentID = f.foreignDepartment.ID.String()
	if _, err := f.employees.CreateEmployee(f.admin.UserID, f.company, request, "ip"); err == nil {
		t.Fatal("create accepted another company's department")
	}
	update := dto.EmployeeRequest{DepartmentID: f.foreignDepartment.ID.String()}
	if _, err := f.employees.UpdateEmployee(f.admin.UserID, f.staff.ID, f.company, update, "ip"); err == nil {
		t.Fatal("update accepted another company's department")
	}
}

func TestLastAdminCannotBeRemoved(t *testing.T) {
	f := newRBACFixture(t)

	_, err := f.employees.UpdateEmployee(f.admin.UserID, f.admin.ID, f.company, dto.EmployeeRequest{RoleID: f.staffRole.ID.String()}, "ip")
	if !errors.Is(err, ErrProtectedRole) {
		t.Fatalf("demote error = %v, want ErrProtectedRole", err)
	}
	if err := f.employees.DeleteEmployee(f.admin.UserID, f.admin.ID, f.company, "ip"); !errors.Is(err, ErrProtectedRole) {
		t.Fatalf("delete error = %v, want ErrProtectedRole", err)
	}
}

func TestDeletedEmployeeLosesAccessAndSession(t *testing.T) {
	f := newRBACFixture(t)
	previousKey := config.Cfg.JWTSecretBytes
	config.Cfg.JWTSecretBytes = []byte("0123456789abcdef0123456789abcdef")
	t.Cleanup(func() { config.Cfg.JWTSecretBytes = previousKey })
	userID := f.staff.UserID.String()
	token, err := utils.GenerateJWT(userID, "Staff", f.company.String(), f.staffRole.ID.String(), f.staff.ID.String(), nil)
	must(t, err)
	must(t, f.redis.Set(t.Context(), "user_profile_complete:"+userID, "true", 0).Err())

	must(t, f.employees.DeleteEmployee(f.admin.UserID, f.staff.ID, f.company, "ip"))

	if f.allowed(t, f.staff.UserID, "shift-management", "read") {
		t.Fatal("deleted employee still has permissions")
	}
	if f.redis.Exists(t.Context(), "user_profile_complete:"+userID).Val() != 0 {
		t.Fatal("profile cache was not cleared")
	}

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/", middleware.JwtAuthMiddleware(), func(c *gin.Context) { c.Status(http.StatusOK) })
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("old token status = %d, want 401", response.Code)
	}
}

func TestRoleManagementCannotEscalate(t *testing.T) {
	f := newRBACFixture(t)
	actor := f.hr.UserID

	if _, err := f.roles.CreateRoleWithPermission(actor, f.company, roleRequest("Super", f.allPermission), "ip"); !errors.Is(err, ErrPrivilegeEscalation) {
		t.Fatalf("create error = %v, want ErrPrivilegeEscalation", err)
	}
	if _, err := f.roles.UpdateRoleWithPermission(actor, f.company, f.hrRole.ID, roleRequest("HR", f.allPermission), "ip"); !errors.Is(err, ErrPrivilegeEscalation) {
		t.Fatalf("self grant error = %v, want ErrPrivilegeEscalation", err)
	}
	if _, err := f.roles.UpdateRoleWithPermission(actor, f.company, f.staffRole.ID, roleRequest("Staff", f.employeeEdit), "ip"); !errors.Is(err, ErrPrivilegeEscalation) {
		t.Fatalf("edit stronger role error = %v, want ErrPrivilegeEscalation", err)
	}
	if err := f.roles.DeleteRoleWithPermission(actor, f.company, f.staffRole.ID, "ip"); err == nil {
		t.Fatal("deleted a role outside the actor's permissions")
	}
}

func TestProtectedAndUsedRoles(t *testing.T) {
	f := newRBACFixture(t)
	actor := f.admin.UserID

	if _, err := f.roles.UpdateRoleWithPermission(actor, f.company, f.adminRole.ID, roleRequest("Boss", f.shiftRead), "ip"); !errors.Is(err, ErrProtectedRole) {
		t.Fatalf("edit Admin error = %v, want ErrProtectedRole", err)
	}
	if err := f.roles.DeleteRoleWithPermission(actor, f.company, f.adminRole.ID, "ip"); !errors.Is(err, ErrProtectedRole) {
		t.Fatalf("delete Admin error = %v, want ErrProtectedRole", err)
	}
	if _, err := f.roles.UpdateRoleWithPermission(actor, f.company, f.staffRole.ID, roleRequest("admin", f.shiftRead), "ip"); err == nil {
		t.Fatal("renamed a role to Admin")
	}
	if _, err := f.roles.UpdateRoleWithPermission(actor, f.company, f.staffRole.ID, roleRequest("hr", f.shiftRead), "ip"); err == nil {
		t.Fatal("renamed a role to a duplicate name")
	}
	if err := f.roles.DeleteRoleWithPermission(actor, f.company, f.staffRole.ID, "ip"); !errors.Is(err, ErrRoleInUse) {
		t.Fatalf("delete used role error = %v, want ErrRoleInUse", err)
	}
}

func TestRoleUpdateAndRenameApplyImmediately(t *testing.T) {
	f := newRBACFixture(t)

	_, err := f.roles.UpdateRoleWithPermission(f.admin.UserID, f.company, f.staffRole.ID, roleRequest("Crew", f.employeeEdit), "ip")
	must(t, err)
	must(t, f.enforcer.LoadPolicy())

	if f.allowed(t, f.staff.UserID, "shift-management", "read") {
		t.Fatal("revoked permission survived the rename")
	}
	if !f.allowed(t, f.staff.UserID, "employee-management", "update") {
		t.Fatal("new permission is not applied")
	}
}
