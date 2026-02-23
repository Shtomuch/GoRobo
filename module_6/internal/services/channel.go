package services

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.uber.org/zap"
)

type Message struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Channel   string             `bson:"channel" json:"channel"`
	Username  string             `bson:"username" json:"username"`
	Text      string             `bson:"text" json:"text"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
}

type Channel struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name      string             `bson:"name" json:"name"`
	CreatedBy string             `bson:"created_by" json:"created_by"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
}

type ChannelService struct {
	messages *mongo.Collection
	channels *mongo.Collection
	logger   *zap.Logger
}

func NewChannelService(db *mongo.Database, logger *zap.Logger) *ChannelService {
	return &ChannelService{
		messages: db.Collection("messages"),
		channels: db.Collection("channels"),
		logger:   logger,
	}
}

func (s *ChannelService) CreateChannel(ctx context.Context, name, createdBy string) (*Channel, error) {
	ch := Channel{
		ID:        primitive.NewObjectID(),
		Name:      name,
		CreatedBy: createdBy,
		CreatedAt: time.Now(),
	}

	_, err := s.channels.InsertOne(ctx, ch)
	if err != nil {
		s.logger.Error("failed to create channel", zap.Error(err))
		return nil, err
	}

	s.logger.Info("channel created", zap.String("name", name), zap.String("by", createdBy))
	return &ch, nil
}

func (s *ChannelService) ListChannels(ctx context.Context) ([]Channel, error) {
	cursor, err := s.channels.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var result []Channel
	if err := cursor.All(ctx, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (s *ChannelService) SendMessage(ctx context.Context, channel, username, text string) (*Message, error) {
	msg := Message{
		ID:        primitive.NewObjectID(),
		Channel:   channel,
		Username:  username,
		Text:      text,
		CreatedAt: time.Now(),
	}

	_, err := s.messages.InsertOne(ctx, msg)
	if err != nil {
		s.logger.Error("failed to send message", zap.Error(err))
		return nil, err
	}

	s.logger.Info("message sent", zap.String("channel", channel), zap.String("user", username))
	return &msg, nil
}

func (s *ChannelService) GetHistory(ctx context.Context, channel string, limit int64) ([]Message, error) {
	opts := options.Find().
		SetSort(bson.D{{Key: "created_at", Value: -1}}).
		SetLimit(limit)

	cursor, err := s.messages.Find(ctx, bson.M{"channel": channel}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var result []Message
	if err := cursor.All(ctx, &result); err != nil {
		return nil, err
	}
	return result, nil
}
