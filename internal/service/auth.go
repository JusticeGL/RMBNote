package service

import (
	"errors"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const settingPINHash = "pin_hash"

const (
	maxFailures = 5
	lockWindow  = 5 * time.Minute
)

// Auth errors.
var (
	ErrAlreadyConfigured = errors.New("PIN 已设置")
	ErrNotConfigured     = errors.New("PIN 尚未设置")
	ErrInvalidPIN        = errors.New("PIN 不正确")
	ErrBadPINFormat      = errors.New("PIN 必须是 4-6 位数字")
	ErrLocked            = errors.New("尝试次数过多，请稍后再试")
)

// AuthService handles PIN verification and JWT issuance. It tracks failed
// login attempts in memory to provide simple brute-force protection.
type AuthService struct {
	db     *gorm.DB
	secret []byte
	ttl    time.Duration

	mu        sync.Mutex
	failCount int
	lockUntil time.Time
}

// NewAuthService constructs an AuthService.
func NewAuthService(db *gorm.DB, secret string, ttl time.Duration) *AuthService {
	return &AuthService{db: db, secret: []byte(secret), ttl: ttl}
}

// IsConfigured reports whether a PIN has been set.
func (s *AuthService) IsConfigured() (bool, error) {
	_, ok, err := GetSetting(s.db, settingPINHash)
	return ok, err
}

// Setup sets the initial PIN. It fails if one already exists.
func (s *AuthService) Setup(pin string) (string, error) {
	if !validPIN(pin) {
		return "", ErrBadPINFormat
	}
	ok, err := s.IsConfigured()
	if err != nil {
		return "", err
	}
	if ok {
		return "", ErrAlreadyConfigured
	}
	if err := s.storePIN(pin); err != nil {
		return "", err
	}
	return s.issueToken()
}

// Login verifies a PIN and returns a signed token on success.
func (s *AuthService) Login(pin string) (string, error) {
	if s.isLocked() {
		return "", ErrLocked
	}
	hash, ok, err := GetSetting(s.db, settingPINHash)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", ErrNotConfigured
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(pin)) != nil {
		s.recordFailure()
		return "", ErrInvalidPIN
	}
	s.resetFailures()
	return s.issueToken()
}

// ChangePIN replaces the PIN after verifying the old one.
func (s *AuthService) ChangePIN(oldPIN, newPIN string) error {
	if !validPIN(newPIN) {
		return ErrBadPINFormat
	}
	hash, ok, err := GetSetting(s.db, settingPINHash)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotConfigured
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(oldPIN)) != nil {
		return ErrInvalidPIN
	}
	return s.storePIN(newPIN)
}

// ParseToken validates a signed token, returning an error if invalid/expired.
func (s *AuthService) ParseToken(tokenStr string) error {
	_, err := jwt.ParseWithClaims(tokenStr, &jwt.RegisteredClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return s.secret, nil
	})
	return err
}

func (s *AuthService) storePIN(pin string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(pin), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return SetSetting(s.db, settingPINHash, string(hash))
}

func (s *AuthService) issueToken() (string, error) {
	now := time.Now()
	claims := jwt.RegisteredClaims{
		Subject:   "family",
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(s.ttl)),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secret)
}

func (s *AuthService) isLocked() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return time.Now().Before(s.lockUntil)
}

func (s *AuthService) recordFailure() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failCount++
	if s.failCount >= maxFailures {
		s.lockUntil = time.Now().Add(lockWindow)
		s.failCount = 0
	}
}

func (s *AuthService) resetFailures() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failCount = 0
	s.lockUntil = time.Time{}
}

func validPIN(pin string) bool {
	if len(pin) < 4 || len(pin) > 6 {
		return false
	}
	for _, r := range pin {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
