package command

import (
	"time"

	"github.com/bagasss3/go-auth/internal/infrastructure/database"
	"github.com/bagasss3/go-auth/pkg/model"
	"github.com/guregu/null/v5"
	"github.com/oklog/ulid/v2"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"golang.org/x/crypto/bcrypt"
)

var migrateAdminCmd = &cobra.Command{
	Use:   "migrate-admin",
	Short: "Insert a default admin user",
	Long:  "Run a one-off insert to create the first admin user in the users table",
	Run:   migrateAdmin,
}

func init() {
	RootCmd.AddCommand(migrateAdminCmd)
}

func migrateAdmin(cmd *cobra.Command, args []string) {
	// init db connection
	database.InitDB()
	defer database.CloseDB()

	db := database.PostgresDB

	// hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		logrus.Fatalf("failed to hash password: %v", err)
	}

	now := time.Now().Unix()

	user := model.User{
		ID:        ulid.Make().String(),
		Email:     "admin@example.com",
		Password:  null.StringFrom(string(hashedPassword)),
		Role:      model.UserRole("admin"),
		Status:    model.UserStatus("active"),
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := db.Create(&user).Error; err != nil {
		logrus.Fatalf("failed to insert admin user: %v", err)
	}

	logrus.WithFields(logrus.Fields{
		"id":    user.ID,
		"email": user.Email,
		"role":  user.Role,
	}).Info("Default admin user created successfully")
}
