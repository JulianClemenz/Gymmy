package services

import (
	"AppFitness/dto"
	"AppFitness/models"
	"errors"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

// Mocks en memoria compartidos para tests unitarios del paquete services
type memUserRepo struct {
	users []models.User
}

func (m *memUserRepo) GetUsers() ([]models.User, error) { return m.users, nil }
func (m *memUserRepo) GetUsersByID(id string) (models.User, error) {
	for _, u := range m.users {
		if u.ID.Hex() == id {
			return u, nil
		}
	}
	return models.User{}, errors.New("no se encontró ningún usuario con el ID proporcionado")
}
func (m *memUserRepo) GetUserByEmail(email string) (models.User, error) {
	for _, u := range m.users {
		if strings.EqualFold(u.Email, email) {
			return u, nil
		}
	}
	return models.User{}, mongo.ErrNoDocuments
}
func (m *memUserRepo) PostUser(user models.User) (*mongo.InsertOneResult, error) {
	if user.ID.IsZero() {
		user.ID = primitive.NewObjectID()
	}
	m.users = append(m.users, user)
	return &mongo.InsertOneResult{InsertedID: user.ID}, nil
}
func (m *memUserRepo) PutUser(user models.User) (*mongo.UpdateResult, error) {
	for i := range m.users {
		if m.users[i].ID == user.ID {
			m.users[i].Name = user.Name
			m.users[i].LastName = user.LastName
			m.users[i].UserName = user.UserName
			m.users[i].Email = user.Email
			m.users[i].Weight = user.Weight
			m.users[i].Height = user.Height
			m.users[i].Experience = user.Experience
			m.users[i].Objetive = user.Objetive
			m.users[i].WeeklyGoal = user.WeeklyGoal
			return &mongo.UpdateResult{MatchedCount: 1, ModifiedCount: 1}, nil
		}
	}
	return &mongo.UpdateResult{}, nil
}
func (m *memUserRepo) AddWeightEntry(id string, entry models.WeightEntry) (*mongo.UpdateResult, error) {
	for i := range m.users {
		if m.users[i].ID.Hex() == id {
			m.users[i].Weight = entry.Weight
			m.users[i].WeightHistory = append(m.users[i].WeightHistory, entry)
			return &mongo.UpdateResult{MatchedCount: 1, ModifiedCount: 1}, nil
		}
	}
	return &mongo.UpdateResult{}, nil
}
func (m *memUserRepo) UpdateNewPassword(d dto.PasswordChange, id string) (int64, error) {
	for i := range m.users {
		if m.users[i].ID.Hex() == id {
			m.users[i].Password = d.NewPassword
			return 1, nil
		}
	}
	return 0, nil
}
func (m *memUserRepo) DeleteUser(id string) (*mongo.DeleteResult, error) {
	return &mongo.DeleteResult{DeletedCount: 1}, nil
}
func (m *memUserRepo) ExistByEmail(email string) (bool, error) {
	for _, u := range m.users {
		if strings.EqualFold(u.Email, email) {
			return true, nil
		}
	}
	return false, nil
}
func (m *memUserRepo) ExistByUserName(userName string) (bool, error) {
	for _, u := range m.users {
		if strings.EqualFold(u.UserName, userName) {
			return true, nil
		}
	}
	return false, nil
}
func (m *memUserRepo) ExistByUserNameExceptID(id string, userName string) (bool, error) {
	for _, u := range m.users {
		if u.ID.Hex() != id && strings.EqualFold(u.UserName, userName) {
			return true, nil
		}
	}
	return false, nil
}

type memSessionRepo struct {
	sessions map[string]models.Session
}

func newMemSessionRepo() *memSessionRepo {
	return &memSessionRepo{sessions: make(map[string]models.Session)}
}
func (m *memSessionRepo) PostSession(s models.Session) (*mongo.InsertOneResult, error) {
	m.sessions[s.ID.Hex()] = s
	return &mongo.InsertOneResult{InsertedID: s.ID}, nil
}
func (m *memSessionRepo) GetSessions() ([]models.Session, error) {
	out := make([]models.Session, 0, len(m.sessions))
	for _, s := range m.sessions {
		out = append(out, s)
	}
	return out, nil
}
func (m *memSessionRepo) GetSessionByID(id string) (models.Session, error) {
	s, ok := m.sessions[id]
	if !ok {
		return models.Session{}, errors.New("sesión no encontrada")
	}
	return s, nil
}
func (m *memSessionRepo) PutSession(s models.Session) (*mongo.UpdateResult, error) {
	m.sessions[s.ID.Hex()] = s
	return &mongo.UpdateResult{ModifiedCount: 1}, nil
}
func (m *memSessionRepo) DeleteSession(id string) (*mongo.DeleteResult, error) {
	if _, ok := m.sessions[id]; !ok {
		return &mongo.DeleteResult{DeletedCount: 0}, nil
	}
	delete(m.sessions, id)
	return &mongo.DeleteResult{DeletedCount: 1}, nil
}
func (m *memSessionRepo) IsUserActive(uid string) (bool, error) {
	now := time.Now()
	for _, s := range m.sessions {
		if s.UserID.Hex() == uid && s.IsActive && s.ExpiresAt.After(now) {
			return true, nil
		}
	}
	return false, nil
}
func (m *memSessionRepo) GetActiveUserIDs() (map[string]bool, error) {
	active := make(map[string]bool)
	now := time.Now()
	for _, s := range m.sessions {
		if s.IsActive && s.ExpiresAt.After(now) {
			active[s.UserID.Hex()] = true
		}
	}
	return active, nil
}

func fastHash(t *testing.T, plain string) string {
	t.Helper()
	b, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("bcrypt MinCost falló: %v", err)
	}
	return string(b)
}

func TestAuthServiceLoginTableDriven(t *testing.T) {
	uid := primitive.NewObjectID()
	uRepo := &memUserRepo{
		users: []models.User{{
			ID:       uid,
			Name:     "Valentina",
			Email:    "valen@test.com",
			Password: fastHash(t, "ClaveCorrecta123"),
			Role:     models.Client,
		}},
	}
	sRepo := newMemSessionRepo()
	authSvc := NewAuthService(uRepo, sRepo)

	cases := []struct {
		name    string
		email   string
		pass    string
		wantErr bool
	}{
		{"login exitoso crea sesión y emite JWT", "valen@test.com", "ClaveCorrecta123", false},
		{"contraseña incorrecta", "valen@test.com", "ClaveErronea999", true},
		{"usuario inexistente", "nadie@test.com", "ClaveCorrecta123", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := authSvc.Login(&dto.LoginRequestDTO{Email: tc.email, Password: tc.pass})
			if tc.wantErr {
				if err == nil {
					t.Fatalf("esperaba error para %s, pero obtuvo éxito", tc.name)
				}
				return
			}
			if err != nil {
				t.Fatalf("error inesperado en login: %v", err)
			}
			if res.AccessToken == "" || res.RefreshToken == "" {
				t.Fatalf("tokens vacíos tras login exitoso")
			}
			if len(sRepo.sessions) != 1 {
				t.Fatalf("esperaba 1 sesión persistida, hay %d", len(sRepo.sessions))
			}
		})
	}
}

func TestAuthServiceRefreshAndLogoutLifecycle(t *testing.T) {
	uid := primitive.NewObjectID()
	uRepo := &memUserRepo{
		users: []models.User{{
			ID:       uid,
			Name:     "Lucas",
			Email:    "lucas@test.com",
			Password: fastHash(t, "Gymmy1234"),
			Role:     models.Client,
		}},
	}
	sRepo := newMemSessionRepo()
	authSvc := NewAuthService(uRepo, sRepo)

	activeSessID := primitive.NewObjectID()
	expiredSessID := primitive.NewObjectID()
	inactiveSessID := primitive.NewObjectID()

	_, _ = sRepo.PostSession(models.Session{
		ID: activeSessID, UserID: uid, IsActive: true,
		CreatedAt: time.Now(), ExpiresAt: time.Now().Add(24 * time.Hour),
	})
	_, _ = sRepo.PostSession(models.Session{
		ID: expiredSessID, UserID: uid, IsActive: true,
		CreatedAt: time.Now().Add(-48 * time.Hour), ExpiresAt: time.Now().Add(-1 * time.Hour),
	})
	_, _ = sRepo.PostSession(models.Session{
		ID: inactiveSessID, UserID: uid, IsActive: false,
		CreatedAt: time.Now(), ExpiresAt: time.Now().Add(24 * time.Hour),
	})

	refreshCases := []struct {
		name         string
		refreshToken string
		wantErr      bool
	}{
		{"sesión activa emite nuevo access token", activeSessID.Hex(), false},
		{"sesión expirada es rechazada", expiredSessID.Hex(), true},
		{"sesión inactiva es rechazada", inactiveSessID.Hex(), true},
		{"formato ObjectID inválido", "token-no-hexadecimal", true},
		{"sesión inexistente", primitive.NewObjectID().Hex(), true},
	}

	for _, tc := range refreshCases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := authSvc.Refresh(&dto.RefreshRequestDTO{RefreshToken: tc.refreshToken})
			if tc.wantErr {
				if err == nil {
					t.Fatalf("esperaba error para %s", tc.name)
				}
				return
			}
			if err != nil || res.AccessToken == "" {
				t.Fatalf("esperaba nuevo access_token, err=%v", err)
			}
		})
	}

	// Logout elimina la sesión activa e impide futuros refresh con ese token
	if err := authSvc.Logout(&dto.RefreshRequestDTO{RefreshToken: activeSessID.Hex()}); err != nil {
		t.Fatalf("Logout falló: %v", err)
	}
	if _, err := authSvc.Refresh(&dto.RefreshRequestDTO{RefreshToken: activeSessID.Hex()}); err == nil {
		t.Fatalf("Refresh debería fallar después de hacer Logout")
	}
}
