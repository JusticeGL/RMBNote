package service

import (
	"errors"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"moneynote/internal/model"
)

const settingPINHash = "pin_hash"

// Claims is the JWT payload. MemberID is non-zero when the user logged in with
// a per-member PIN, so their entries can be auto-attributed.
type Claims struct {
	MemberID uint `json:"mid,omitempty"`
	jwt.RegisteredClaims
}

// MemberInfo identifies the logged-in member (nil/zero for family logins).
type MemberInfo struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

// LoginResult is returned on a successful login.
type LoginResult struct {
	Token  string      `json:"token"`
	Member *MemberInfo `json:"member"`
}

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

// IsConfigured reports whether any login is possible: a family PIN or at least
// one per-member credential (the latter is always seeded).
func (s *AuthService) IsConfigured() (bool, error) {
	if _, ok, err := GetSetting(s.db, settingPINHash); err != nil {
		return false, err
	} else if ok {
		return true, nil
	}
	var n int64
	if err := s.db.Model(&model.MemberCredential{}).Count(&n).Error; err != nil {
		return false, err
	}
	return n > 0, nil
}

// Setup sets the initial family PIN. It fails if the system is already usable —
// i.e. a family PIN or any per-member credential already exists — so the public
// setup endpoint cannot be abused to mint a privileged token on a live install.
func (s *AuthService) Setup(pin string) (*LoginResult, error) {
	if !validPIN(pin) {
		return nil, ErrBadPINFormat
	}
	if configured, err := s.IsConfigured(); err != nil {
		return nil, err
	} else if configured {
		return nil, ErrAlreadyConfigured
	}
	if err := s.storePIN(pin); err != nil {
		return nil, err
	}
	token, err := s.issueToken(0)
	if err != nil {
		return nil, err
	}
	return &LoginResult{Token: token}, nil
}

// Login verifies a PIN. A per-member PIN yields a member-scoped token; the
// family PIN yields an unattributed token.
func (s *AuthService) Login(pin string) (*LoginResult, error) {
	if s.isLocked() {
		return nil, ErrLocked
	}
	// Per-member credentials take precedence.
	if member, ok, err := s.matchMember(pin); err != nil {
		return nil, err
	} else if ok {
		s.resetFailures()
		token, err := s.issueToken(member.ID)
		if err != nil {
			return nil, err
		}
		return &LoginResult{Token: token, Member: member}, nil
	}
	// Fall back to the family/master PIN.
	if hash, ok, err := GetSetting(s.db, settingPINHash); err != nil {
		return nil, err
	} else if ok && bcrypt.CompareHashAndPassword([]byte(hash), []byte(pin)) == nil {
		s.resetFailures()
		token, err := s.issueToken(0)
		if err != nil {
			return nil, err
		}
		return &LoginResult{Token: token}, nil
	}
	s.recordFailure()
	return nil, ErrInvalidPIN
}

// matchMember returns the member whose credential matches the PIN, if any.
func (s *AuthService) matchMember(pin string) (*MemberInfo, bool, error) {
	var creds []model.MemberCredential
	if err := s.db.Find(&creds).Error; err != nil {
		return nil, false, err
	}
	for _, c := range creds {
		if bcrypt.CompareHashAndPassword([]byte(c.PINHash), []byte(pin)) == nil {
			var m model.Member
			if err := s.db.First(&m, c.MemberID).Error; err != nil {
				return nil, false, err
			}
			return &MemberInfo{ID: m.ID, Name: m.Name}, true, nil
		}
	}
	return nil, false, nil
}

// Member looks up a member by id for the /auth/me endpoint.
func (s *AuthService) Member(id uint) (*MemberInfo, error) {
	if id == 0 {
		return nil, nil
	}
	var m model.Member
	err := s.db.First(&m, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &MemberInfo{ID: m.ID, Name: m.Name}, nil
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

// ParseToken validates a signed token and returns its claims.
func (s *AuthService) ParseToken(tokenStr string) (*Claims, error) {
	claims := &Claims{}
	_, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return s.secret, nil
	})
	if err != nil {
		return nil, err
	}
	return claims, nil
}

func (s *AuthService) storePIN(pin string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(pin), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return SetSetting(s.db, settingPINHash, string(hash))
}

func (s *AuthService) issueToken(memberID uint) (string, error) {
	now := time.Now()
	claims := Claims{
		MemberID: memberID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "family",
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.ttl)),
		},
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
