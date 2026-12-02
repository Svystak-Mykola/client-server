package api

import (
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"net/http"
	"practice5/internal/auth"
	"practice5/internal/model"
	"strconv"
	"strings"
)

type CreateIncidentDTO struct {
	Title       string `json:"title" binding:"required,min=3,max=100"`
	Description string `json:"description" binding:"required"`
	Priority    string `json:"priority" binding:"required,oneof=low medium high critical"`
}
type UpdateStatusDTO struct {
	Status string `json:"status" binding:"required,oneof=open in_progress resolved closed"`
}
type RegisterDTO struct {
	Email    string `json:"email" binding:"required,email,max=254"`
	Password string `json:"password" binding:"required,min=6"`
}
type LoginDTO struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}
type ErrorResponse struct {
	Error  string       `json:"error"`
	Fields []FieldError `json:"fields,omitempty"`
}
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}
type TokenResponse struct {
	Token string `json:"token"`
}
type API struct {
	DB     *gorm.DB
	Secret string
}

func (a *API) Routes(r *gin.Engine) {
	v := r.Group("/api/v1")
	v.POST("/auth/register", a.Register)
	v.POST("/auth/login", a.Login)
	v.GET("/incidents", a.List)
	v.GET("/incidents/:id", a.Get)
	p := v.Group("/incidents", auth.Middleware(a.Secret))
	p.POST("", a.Create)
	p.PATCH("/:id/status", a.Update)
	p.DELETE("/:id", a.Delete)
}
func fail(c *gin.Context, status int, msg string) { c.JSON(status, ErrorResponse{Error: msg}) }
func bind(c *gin.Context, d interface{}) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
	if e := c.ShouldBindJSON(d); e != nil {
		var ve validator.ValidationErrors
		var big *http.MaxBytesError
		if errors.As(e, &big) {
			fail(c, 413, "Request too large")
		} else if errors.As(e, &ve) {
			fields := []FieldError{}
			for _, f := range ve {
				msg := "invalid value: " + f.Tag()
				if f.Param() != "" {
					msg += " " + f.Param()
				}
				fields = append(fields, FieldError{strings.ToLower(f.Field()), msg})
			}
			c.JSON(400, ErrorResponse{Error: "Validation failed", Fields: fields})
		} else {
			fail(c, 400, "Invalid JSON")
		}
		return false
	}
	return true
}
func (a *API) find(c *gin.Context) (model.Incident, bool) {
	var i model.Incident
	id, e := strconv.ParseUint(c.Param("id"), 10, 32)
	if e != nil || id == 0 {
		fail(c, 400, "Invalid ID")
		return i, false
	}
	e = a.DB.WithContext(c.Request.Context()).First(&i, id).Error
	if errors.Is(e, gorm.ErrRecordNotFound) {
		fail(c, 404, "Incident not found")
		return i, false
	}
	if e != nil {
		fail(c, 500, "Database error")
		return i, false
	}
	return i, true
}

// Register godoc
// @Summary Register engineer
// @Tags auth
// @Accept json
// @Produce json
// @Param body body RegisterDTO true "Registration"
// @Success 201 {object} model.User
// @Failure 400 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Router /auth/register [post]
func (a *API) Register(c *gin.Context) {
	var d RegisterDTO
	if !bind(c, &d) {
		return
	}
	if len(d.Password) > 72 {
		fail(c, 400, "Password exceeds 72 bytes")
		return
	}
	h, e := bcrypt.GenerateFromPassword([]byte(d.Password), bcrypt.DefaultCost)
	if e != nil {
		fail(c, 500, "Password hashing failed")
		return
	}
	u := model.User{Email: strings.ToLower(d.Email), PasswordHash: string(h)}
	e = a.DB.WithContext(c.Request.Context()).Create(&u).Error
	if errors.Is(e, gorm.ErrDuplicatedKey) {
		fail(c, 409, "Email already registered")
		return
	}
	if e != nil {
		fail(c, 500, "Database error")
		return
	}
	c.JSON(201, u)
}

// Login godoc
// @Summary Log in
// @Tags auth
// @Accept json
// @Produce json
// @Param body body LoginDTO true "Credentials"
// @Success 200 {object} TokenResponse
// @Failure 401 {object} ErrorResponse
// @Router /auth/login [post]
func (a *API) Login(c *gin.Context) {
	var d LoginDTO
	if !bind(c, &d) {
		return
	}
	var u model.User
	e := a.DB.WithContext(c.Request.Context()).Where("email = ?", strings.ToLower(d.Email)).First(&u).Error
	if errors.Is(e, gorm.ErrRecordNotFound) {
		fail(c, 401, "Invalid credentials")
		return
	}
	if e != nil {
		fail(c, 500, "Database error")
		return
	}
	if len(d.Password) > 72 || bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(d.Password)) != nil {
		fail(c, 401, "Invalid credentials")
		return
	}
	t, e := auth.Issue(u.ID, a.Secret)
	if e != nil {
		fail(c, 500, "Token generation failed")
		return
	}
	c.JSON(200, TokenResponse{t})
}

// List godoc
// @Summary List incidents
// @Tags incidents
// @Produce json
// @Success 200 {array} model.Incident
// @Router /incidents [get]
func (a *API) List(c *gin.Context) {
	items := []model.Incident{}
	if e := a.DB.WithContext(c.Request.Context()).Order("id asc").Find(&items).Error; e != nil {
		fail(c, 500, "Database error")
		return
	}
	c.JSON(200, items)
}

// Get godoc
// @Summary Get incident
// @Tags incidents
// @Produce json
// @Param id path int true "Incident ID"
// @Success 200 {object} model.Incident
// @Failure 404 {object} ErrorResponse
// @Router /incidents/{id} [get]
func (a *API) Get(c *gin.Context) {
	if i, ok := a.find(c); ok {
		c.JSON(200, i)
	}
}

// Create godoc
// @Summary Create incident
// @Tags incidents
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body CreateIncidentDTO true "Incident"
// @Success 201 {object} model.Incident
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Router /incidents [post]
func (a *API) Create(c *gin.Context) {
	var d CreateIncidentDTO
	if !bind(c, &d) {
		return
	}
	d.Title = strings.TrimSpace(d.Title)
	d.Description = strings.TrimSpace(d.Description)
	if len([]rune(d.Title)) < 3 || d.Description == "" {
		fail(c, 400, "Title or description is invalid")
		return
	}
	i := model.Incident{Title: d.Title, Description: d.Description, Priority: d.Priority, Status: "open", UserID: c.MustGet("userID").(uint)}
	if e := a.DB.WithContext(c.Request.Context()).Create(&i).Error; e != nil {
		fail(c, 500, "Database error")
		return
	}
	c.Header("Location", "/api/v1/incidents/"+strconv.FormatUint(uint64(i.ID), 10))
	c.JSON(201, i)
}

// Update godoc
// @Summary Update incident status
// @Tags incidents
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Incident ID"
// @Param body body UpdateStatusDTO true "Status"
// @Success 200 {object} model.Incident
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /incidents/{id}/status [patch]
func (a *API) Update(c *gin.Context) {
	var d UpdateStatusDTO
	if !bind(c, &d) {
		return
	}
	i, ok := a.find(c)
	if !ok {
		return
	}
	res := a.DB.WithContext(c.Request.Context()).Model(&i).Update("status", d.Status)
	if res.Error != nil {
		fail(c, 500, "Database error")
		return
	}
	if res.RowsAffected == 0 {
		fail(c, 404, "Incident not found")
		return
	}
	i.Status = d.Status
	c.JSON(200, i)
}

// Delete godoc
// @Summary Delete incident
// @Tags incidents
// @Security BearerAuth
// @Param id path int true "Incident ID"
// @Success 204 "No Content"
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /incidents/{id} [delete]
func (a *API) Delete(c *gin.Context) {
	i, ok := a.find(c)
	if !ok {
		return
	}
	res := a.DB.WithContext(c.Request.Context()).Delete(&i)
	if res.Error != nil {
		fail(c, 500, "Database error")
		return
	}
	if res.RowsAffected == 0 {
		fail(c, 404, "Incident not found")
		return
	}
	c.Status(204)
}
