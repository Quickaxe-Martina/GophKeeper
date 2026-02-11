package service

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/Quickaxe-Martina/GophKeeper/internal/logger"
	"github.com/Quickaxe-Martina/GophKeeper/internal/server/config"
	"github.com/Quickaxe-Martina/GophKeeper/internal/server/model"
	"github.com/Quickaxe-Martina/GophKeeper/internal/server/storage"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

// ErrEmptyCredentials username or password are required
var ErrEmptyCredentials = errors.New("username and password are required")

// ErrInvalidCredentials returned when login fails.
var ErrInvalidCredentials = errors.New("invalid credentials")

// KeeperService handles business logic for password management
type KeeperService struct {
	store  storage.Storage
	cfg    *config.Config
	cipher cipher.Block
}

// NewKeeperService creates a new KeeperService
func NewKeeperService(store storage.Storage, cfg *config.Config) (*KeeperService, error) {
	if len(cfg.EncryptionKey) != 32 {
		return nil, fmt.Errorf("encryption key must be 32 bytes, got %d", len(cfg.EncryptionKey))
	}

	block, err := aes.NewCipher([]byte(cfg.EncryptionKey))
	if err != nil {
		return nil, fmt.Errorf("invalid encryption key: %w", err)
	}

	return &KeeperService{
		store:  store,
		cfg:    cfg,
		cipher: block,
	}, nil
}

// Register registers a new user
func (s *KeeperService) Register(ctx context.Context, username, password string) error {
	if username == "" || password == "" {
		return ErrEmptyCredentials
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	_, err = s.store.CreateUser(ctx, username, string(hash))
	if err != nil {
		if errors.Is(err, storage.ErrUserExists) {
			return storage.ErrUserExists
		}
		return err
	}
	return nil
}

// Login authenticates a user
func (s *KeeperService) Login(ctx context.Context, username, password string) (storage.User, error) {
	if username == "" || password == "" {
		return storage.User{}, ErrEmptyCredentials
	}

	user, err := s.store.GetUserByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, storage.ErrUserNotFound) {
			return storage.User{}, ErrInvalidCredentials
		}
		return storage.User{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return storage.User{}, ErrInvalidCredentials
	}

	return user, nil
}

// CreateData creates a new encrypted data item
func (s *KeeperService) CreateData(ctx context.Context, userID int, req model.CreateDataRequest) error {
	if err := req.Validate(); err != nil {
		return err
	}

	dataJSON, err := json.Marshal(req.Data)
	if err != nil {
		return err
	}

	encryptedData, err := s.encrypt(dataJSON)
	if err != nil {
		return err
	}

	item := storage.DataItem{
		UserID:   userID,
		DataType: req.DataType,
		Name:     req.Name,
		Data:     encryptedData,
		Metadata: req.Metadata,
	}

	return s.store.CreateData(ctx, item)
}

// GetData retrieves and decrypts a data item
func (s *KeeperService) GetData(ctx context.Context, id string, userID int) (model.DataResponse, error) {
	item, err := s.store.GetData(ctx, id, userID)
	if err != nil {
		return model.DataResponse{}, err
	}

	decryptedData, err := s.decrypt(item.Data)
	if err != nil {
		return model.DataResponse{}, err
	}

	var data map[string]interface{}
	if err := json.Unmarshal(decryptedData, &data); err != nil {
		return model.DataResponse{}, err
	}

	return model.DataResponse{
		ID:        item.ID,
		DataType:  item.DataType,
		Name:      item.Name,
		Data:      data,
		Metadata:  item.Metadata,
		CreatedAt: item.CreatedAt,
		UpdatedAt: item.UpdatedAt,
	}, nil
}

// ListData lists all data items for a user
func (s *KeeperService) ListData(ctx context.Context, userID int) ([]model.DataResponse, error) {
	items, err := s.store.ListData(ctx, userID)
	if err != nil {
		return nil, err
	}

	responses := make([]model.DataResponse, 0, len(items))
	for _, item := range items {
		decryptedData, err := s.decrypt(item.Data)
		if err != nil {
			logger.Log.Error("decrypt data failed", zap.String("id", item.ID), zap.Error(err))
			continue
		}

		var data map[string]interface{}
		if err := json.Unmarshal(decryptedData, &data); err != nil {
			logger.Log.Error("unmarshal data failed", zap.String("id", item.ID), zap.Error(err))
			continue
		}

		responses = append(responses, model.DataResponse{
			ID:        item.ID,
			DataType:  item.DataType,
			Name:      item.Name,
			Data:      data,
			Metadata:  item.Metadata,
			CreatedAt: item.CreatedAt,
			UpdatedAt: item.UpdatedAt,
		})
	}

	return responses, nil
}

// ListDataSince lists all data items updated since given time
func (s *KeeperService) ListDataSince(ctx context.Context, userID int, since model.SyncRequest) ([]model.DataResponse, error) {
	items, err := s.store.GetDataSince(ctx, userID, since.LastSyncTime)
	if err != nil {
		return nil, err
	}

	responses := make([]model.DataResponse, 0, len(items))
	for _, item := range items {
		decryptedData, err := s.decrypt(item.Data)
		if err != nil {
			logger.Log.Error("decrypt data failed (sync)", zap.String("id", item.ID), zap.Error(err))
			continue
		}

		var data map[string]interface{}
		if err := json.Unmarshal(decryptedData, &data); err != nil {
			logger.Log.Error("unmarshal data failed (sync)", zap.String("id", item.ID), zap.Error(err))
			continue
		}

		responses = append(responses, model.DataResponse{
			ID:        item.ID,
			DataType:  item.DataType,
			Name:      item.Name,
			Data:      data,
			Metadata:  item.Metadata,
			CreatedAt: item.CreatedAt,
			UpdatedAt: item.UpdatedAt,
		})
	}

	return responses, nil
}

// UpdateData updates an existing data item
func (s *KeeperService) UpdateData(ctx context.Context, id string, userID int, req model.UpdateDataRequest) error {
	item, err := s.store.GetData(ctx, id, userID)
	if err != nil {
		return err
	}

	if req.Name != "" {
		item.Name = req.Name
	}

	if req.Data != nil {
		dataJSON, err := json.Marshal(req.Data)
		if err != nil {
			return err
		}
		encryptedData, err := s.encrypt(dataJSON)
		if err != nil {
			return err
		}
		item.Data = encryptedData
	}

	if req.Metadata != "" {
		item.Metadata = req.Metadata
	}

	return s.store.UpdateData(ctx, item)
}

// DeleteData deletes a data item
func (s *KeeperService) DeleteData(ctx context.Context, id string, userID int) error {
	return s.store.DeleteData(ctx, id, userID)
}

// encrypt encrypts data using AES-GCM
func (s *KeeperService) encrypt(data []byte) ([]byte, error) {
	gcm, err := cipher.NewGCM(s.cipher)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	ciphertext := gcm.Seal(nonce, nonce, data, nil)
	return ciphertext, nil
}

// decrypt decrypts data using AES-GCM
func (s *KeeperService) decrypt(data []byte) ([]byte, error) {
	gcm, err := cipher.NewGCM(s.cipher)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return nil, errors.New("invalid ciphertext")
	}

	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, err
	}

	return plaintext, nil
}
