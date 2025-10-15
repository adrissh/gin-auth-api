package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/adrissh/gin-auth-api/config"
	"github.com/adrissh/gin-auth-api/dto"
	"github.com/adrissh/gin-auth-api/models"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

type RegisPayload struct {
	Email    string `json:"email"`
	Name     string `json:"name"`
	Username string `json:"username"`
	Password string `json:"password"`
}

var ConstraintMap = map[string]string{
	"uni_users_email":    "email",
	"uni_users_username": "username",
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func RegisterUser(c *gin.Context) {
	var reqPayload RegisPayload
	if err := c.ShouldBind(&reqPayload); err != nil {
		fmt.Print(reqPayload)
	}

	passwdHash, _ := HashPassword(reqPayload.Password)
	user := models.User{
		Uuid:     uuid.New(),
		Username: reqPayload.Username,
		Email:    reqPayload.Email,
		Name:     reqPayload.Name,
		Password: passwdHash,
	}

	db := config.ConnectDB()
	result := db.Create(&user)

	psqlError, _ := result.Error.(*pgconn.PgError)

	postgresqlerror, _ := json.MarshalIndent(psqlError, "", "\t")
	fmt.Println("error raw : ", string(postgresqlerror))

	if psqlError != nil {

		field, found := ConstraintMap[psqlError.ConstraintName]
		if !found {
			fmt.Println("Unknow field")
		}
		message := fmt.Sprintf("%s already exists", field)

		if psqlError.Code == "23505" {
			c.JSON(http.StatusConflict, dto.ErrorResponse{
				Status:     "error",
				StatusCode: http.StatusConflict,
				Message:    "Conflict Error",
				Timestamp:  time.Now().Format(time.RFC3339),
				Details: map[string]string{
					"field":   field,
					"message": message,
				},
			})
			return

		}
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Status:     "succes",
		StatusCode: http.StatusOK,
		Message:    "Registration completed successfully",
		Timestamp:  time.Now().Format(time.RFC3339),
		Data: map[string]string{
			"email":    reqPayload.Email,
			"name":     reqPayload.Name,
			"username": reqPayload.Username,
		},
	})
}

func AuthHandler(c *gin.Context) {
	fmt.Println("Auth handler")
	c.JSON(http.StatusOK, dto.SuccessResponse{
		Status:     "success",
		StatusCode: http.StatusOK,
		Message:    "successfully",
		Timestamp:  time.Now().Format(time.RFC3339),
		Data:       "hello",
	})
}
