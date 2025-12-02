package service

import (
	"context"
	"fmt"

	"bank-bug-server-fixed/internal/model"
	"bank-bug-server-fixed/internal/repository"
	"github.com/sirupsen/logrus"
)

type UserService interface {
	CreateUser(ctx context.Context, req model.CreateUserRequest) (*model.CreateUserResponse, error)
	GetUser(ctx context.Context, userID int) (*model.UserWithAccounts, error)
	GetAllUsers(ctx context.Context) ([]model.User, error)
}

type userService struct {
	repo   *repository.Repository
	logger *logrus.Logger
}

// NewUserService creates a new user service
func NewUserService(repo *repository.Repository, logger *logrus.Logger) UserService {
	return &userService{
		repo:   repo,
		logger: logger,
	}
}

func (s *userService) CreateUser(ctx context.Context, req model.CreateUserRequest) (*model.CreateUserResponse, error) {
	if req.Username == "" {
		return nil, model.ErrInvalidUsername
	}

	s.logger.WithFields(logrus.Fields{
		"username": req.Username,
	}).Info("Creating user")

	userID, err := s.repo.User.Create(ctx, req.Username)
	if err != nil {
		if err == model.ErrUserExists {
			s.logger.WithFields(logrus.Fields{
				"username": req.Username,
			}).Warn("User already exists")
			return nil, err
		}
		s.logger.WithError(err).Error("Failed to create user")
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	s.logger.WithFields(logrus.Fields{
		"user_id":  userID,
		"username": req.Username,
	}).Info("User created successfully")

	return &model.CreateUserResponse{
		Message: "User created successfully",
		UserID:  userID,
	}, nil
}

func (s *userService) GetUser(ctx context.Context, userID int) (*model.UserWithAccounts, error) {
	s.logger.WithFields(logrus.Fields{
		"user_id": userID,
	}).Debug("Getting user")

	user, err := s.repo.User.FindByID(ctx, userID)
	if err != nil {
		if err == model.ErrUserNotFound {
			return nil, err
		}
		s.logger.WithError(err).Error("Failed to get user")
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	accounts, err := s.repo.Account.FindByUserID(ctx, userID)
	if err != nil {
		s.logger.WithError(err).Error("Failed to get user accounts")
		return nil, fmt.Errorf("failed to get user accounts: %w", err)
	}

	accountsWithCards := make([]model.AccountWithCards, 0, len(accounts))
	for _, account := range accounts {
		cards, err := s.repo.Card.FindByAccountID(ctx, account.AccountID)
		if err != nil {
			s.logger.WithError(err).WithFields(logrus.Fields{
				"account_id": account.AccountID,
			}).Error("Failed to get account cards")
			continue
		}
		accountsWithCards = append(accountsWithCards, model.AccountWithCards{
			Account: account,
			Cards:   cards,
		})
	}

	return &model.UserWithAccounts{
		User:     *user,
		Accounts: accountsWithCards,
	}, nil
}

func (s *userService) GetAllUsers(ctx context.Context) ([]model.User, error) {
	s.logger.Debug("Getting all users")

	users, err := s.repo.User.FindAll(ctx)
	if err != nil {
		s.logger.WithError(err).Error("Failed to get users")
		return nil, fmt.Errorf("failed to get users: %w", err)
	}

	return users, nil
}

