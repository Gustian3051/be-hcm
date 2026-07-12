package middleware

import "github.com/gin-gonic/gin"

const (
	CtxUserIDKey           = "user_id"
	CtxEmployeeIDKey       = "employee_id"
	CtxCompanyProfileIDKey = "company_profile_id"
	CtxRoleIDKey           = "role_id"
	CtxRoleKey             = "role"
)

func GetUserID(c *gin.Context) string {
	return getString(c, CtxUserIDKey)
}

func GetCompanyProfileID(c *gin.Context) string {
	return getString(c, CtxCompanyProfileIDKey)
}

func GetRoleID(c *gin.Context) string {
	return getString(c, CtxRoleIDKey)
}

func GetRole(c *gin.Context) string {
	return getString(c, CtxRoleKey)
}

func GetEmployeeID(c *gin.Context) string {
	return getString(c, CtxEmployeeIDKey)
}

func GetAccessToken(c *gin.Context) string {
	return getString(c, "access_token")
}

func getString(c *gin.Context, key string) string {
	value, exists := c.Get(key)
	if !exists {
		return ""
	}

	text, ok := value.(string)
	if !ok {
		return ""
	}

	return text
}
