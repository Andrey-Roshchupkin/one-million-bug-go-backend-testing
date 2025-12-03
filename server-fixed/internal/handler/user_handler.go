package handler

import (
	"net/http"
	"strconv"

	"bank-bug-server-fixed/internal/model"
	"bank-bug-server-fixed/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type UserHandler struct {
	service service.UserService
	logger  *logrus.Logger
}

// NewUserHandler creates a new user handler
func NewUserHandler(userService service.UserService, logger *logrus.Logger) *UserHandler {
	return &UserHandler{
		service: userService,
		logger:  logger,
	}
}

// CreateUser handles POST /api/users
// @Summary Create a new user
// @Description Creates a new user with a unique username
// @Tags users
// @Accept json
// @Produce json
// @Param user body model.CreateUserRequest true "User data"
// @Success 201 {object} model.CreateUserResponse "User created successfully"
// @Failure 400 {object} model.ErrorResponse "Username is required"
// @Failure 409 {object} model.ErrorResponse "User with this username already exists"
// @Failure 500 {object} model.ErrorResponse "Failed to create user"
// @Router /users [post]
func (h *UserHandler) CreateUser(c *gin.Context) {
	ctx, cancel := getContextWithTimeout(c)
	defer cancel()

	var req model.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "Username is required"})
		return
	}

	resp, err := h.service.CreateUser(ctx, req)
	if err != nil {
		handleError(c, err, h.logger)
		return
	}

	c.JSON(http.StatusCreated, resp)
}

// GetUsers handles GET /api/users
// @Summary Get all users
// @Description Retrieves a list of all users
// @Tags users
// @Produce json
// @Success 200 {array} model.User "List of users"
// @Failure 500 {object} model.ErrorResponse "Failed to get users"
// @Router /users [get]
func (h *UserHandler) GetUsers(c *gin.Context) {
	ctx, cancel := getContextWithTimeout(c)
	defer cancel()

	users, err := h.service.GetAllUsers(ctx)
	if err != nil {
		handleError(c, err, h.logger)
		return
	}

	c.JSON(http.StatusOK, users)
}

// GetUserByID handles GET /api/users/:userId
// @Summary Get user by ID
// @Description Retrieves user information including all accounts and cards
// @Tags users
// @Produce json
// @Param userId path int true "User ID"
// @Success 200 {object} model.UserWithAccounts "User data with accounts and cards"
// @Failure 404 {object} model.ErrorResponse "User not found"
// @Failure 500 {object} model.ErrorResponse "Failed to get user data"
// @Router /users/{userId} [get]
func (h *UserHandler) GetUserByID(c *gin.Context) {
	ctx, cancel := getContextWithTimeout(c)
	defer cancel()

	userIDStr := c.Param("userId")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "Invalid user ID"})
		return
	}

	user, err := h.service.GetUser(ctx, userID)
	if err != nil {
		handleError(c, err, h.logger)
		return
	}

	c.JSON(http.StatusOK, user)
}
