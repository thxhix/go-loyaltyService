package security

import (
	"github.com/golang-jwt/jwt/v5"
	"github.com/thxhix/go-loyaltyService/internal/config"
	"github.com/thxhix/go-loyaltyService/internal/middleware"
	"golang.org/x/crypto/bcrypt"
)

// Хешируем пароль для безопасности
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

// Проверяем пароль на совпадение
func CheckPasswordHash(password string, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// ! В задаче нет цели в безопасности, но понятное дело, что надо хранить активные
// токены в БД и в случае необходимости "обнулять" и тд, но возможно я это сделаю позднее..
// TODO: По возможности сделать безопаснее ради опыта

func GenerateToken(userID string, cfg *config.Config) (string, error) {
	claims := jwt.MapClaims{
		middleware.UserIDKey: userID,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(cfg.SecretKey))
}
