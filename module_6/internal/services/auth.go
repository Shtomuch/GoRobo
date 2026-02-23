package services

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserExists   = errors.New("user already exists")
	ErrInvalidCreds = errors.New("invalid credentials")
)

type User struct {
	ID       primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Username string             `bson:"username" json:"username"`
	Password string             `bson:"password" json:"-"`
}

type AuthService struct {
	collection *mongo.Collection
	logger     *zap.Logger
}

func NewAuthService(db *mongo.Database, logger *zap.Logger) *AuthService {
	return &AuthService{
		collection: db.Collection("users"),
		logger:     logger,
	}
}

func (s *AuthService) Register(ctx context.Context, username, password string) (*User, error) {
	var existing User
	err := s.collection.FindOne(ctx, bson.M{"username": username}).Decode(&existing)
	if err == nil {
		s.logger.Warn("registration attempt for existing user", zap.String("username", username))
		return nil, ErrUserExists
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		s.logger.Error("failed to hash password", zap.Error(err))
		return nil, err
	}

	user := User{
		ID:       primitive.NewObjectID(),
		Username: username,
		Password: string(hashed),
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_, err = s.collection.InsertOne(ctx, user)
	if err != nil {
		s.logger.Error("failed to insert user", zap.Error(err))
		return nil, err
	}

	s.logger.Info("user registered", zap.String("username", username))
	return &user, nil
}

func (s *AuthService) Login(ctx context.Context, username, password string) (*User, error) {
	var user User
	err := s.collection.FindOne(ctx, bson.M{"username": username}).Decode(&user)
	if err != nil {
		s.logger.Warn("login attempt for unknown user", zap.String("username", username))
		return nil, ErrInvalidCreds
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		s.logger.Warn("invalid password attempt", zap.String("username", username))
		return nil, ErrInvalidCreds
	}

	s.logger.Info("user logged in", zap.String("username", username))
	return &user, nil
}
