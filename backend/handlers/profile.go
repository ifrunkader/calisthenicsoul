package handlers

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"calisthenicsoul/config"
	"calisthenicsoul/middleware"
	"calisthenicsoul/models"
)

type ProfileHandler struct {
	db *config.Database
}

type ProfileUpdateRequest struct {
	Age           *int     `json:"age"`
	HeightCm      *float64 `json:"height_cm"`
	WeightKg      *float64 `json:"weight_kg"`
	Goal          string   `json:"goal" binding:"omitempty,oneof=bulk cut maintain"`
	FitnessLevel  string   `json:"fitness_level" binding:"omitempty,oneof=beginner intermediate advanced"`
	ActivityLevel *float64 `json:"activity_level"`
}

func NewProfileHandler(db *config.Database) *ProfileHandler {
	return &ProfileHandler{db: db}
}

// GetProfile retrieves the user's profile
func (h *ProfileHandler) GetProfile(c *gin.Context) {
	userID := middleware.GetUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Get user profile
	query := `
		SELECT age, height_cm, weight_kg, goal, fitness_level, activity_level, created_at, updated_at
		FROM user_profiles 
		WHERE user_id = $1
	`

	var profile models.UserProfile
	err := h.db.QueryRow(query, userID).Scan(
		&profile.Age, &profile.HeightCm, &profile.WeightKg, &profile.Goal,
		&profile.FitnessLevel, &profile.ActivityLevel, &profile.CreatedAt, &profile.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		// Profile doesn't exist yet, return default values
		profile = models.UserProfile{
			UserID:        uuid.MustParse(userID),
			Goal:          "maintain",
			FitnessLevel:  "beginner",
			ActivityLevel: 1.5,
		}
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch profile"})
		return
	} else {
		profile.UserID = uuid.MustParse(userID)
	}

	c.JSON(http.StatusOK, profile)
}

// UpdateProfile updates the user's profile
func (h *ProfileHandler) UpdateProfile(c *gin.Context) {
	userID := middleware.GetUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req ProfileUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate activity level
	if req.ActivityLevel != nil && (*req.ActivityLevel < 1.2 || *req.ActivityLevel > 2.5) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Activity level must be between 1.2 and 2.5"})
		return
	}

	// Set defaults for empty values
	goal := req.Goal
	if goal == "" {
		goal = "maintain"
	}

	fitnessLevel := req.FitnessLevel
	if fitnessLevel == "" {
		fitnessLevel = "beginner"
	}

	activityLevel := req.ActivityLevel
	if activityLevel == nil {
		defaultActivity := 1.5
		activityLevel = &defaultActivity
	}

	// Upsert profile
	query := `
		INSERT INTO user_profiles (user_id, age, height_cm, weight_kg, goal, fitness_level, activity_level)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (user_id) 
		DO UPDATE SET 
			age = EXCLUDED.age,
			height_cm = EXCLUDED.height_cm,
			weight_kg = EXCLUDED.weight_kg,
			goal = EXCLUDED.goal,
			fitness_level = EXCLUDED.fitness_level,
			activity_level = EXCLUDED.activity_level,
			updated_at = CURRENT_TIMESTAMP
		RETURNING age, height_cm, weight_kg, goal, fitness_level, activity_level, created_at, updated_at
	`

	var profile models.UserProfile
	err := h.db.QueryRow(query, userID, req.Age, req.HeightCm, req.WeightKg, goal, fitnessLevel, activityLevel).Scan(
		&profile.Age, &profile.HeightCm, &profile.WeightKg, &profile.Goal,
		&profile.FitnessLevel, &profile.ActivityLevel, &profile.CreatedAt, &profile.UpdatedAt,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update profile"})
		return
	}

	profile.UserID = uuid.MustParse(userID)

	c.JSON(http.StatusOK, profile)
}
