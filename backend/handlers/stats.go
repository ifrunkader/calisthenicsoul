package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"calisthenicsoul/config"
	"calisthenicsoul/middleware"
)

type StatsHandler struct {
	db *config.Database
}

type UserStatsResponse struct {
	UserID          uuid.UUID  `json:"user_id"`
	TotalXP         int64      `json:"total_xp"`
	Level           int        `json:"level"`
	CurrentStreak   int        `json:"current_streak"`
	LongestStreak   int        `json:"longest_streak"`
	TotalWorkouts   int        `json:"total_workouts"`
	LastWorkoutDate *time.Time `json:"last_workout_date"`
	NextLevelXP     int64      `json:"next_level_xp"`
	ProgressToNext  float64    `json:"progress_to_next"`
}

func NewStatsHandler(db *config.Database) *StatsHandler {
	return &StatsHandler{db: db}
}

// GetStats retrieves user's statistics
func (h *StatsHandler) GetStats(c *gin.Context) {
	userID := middleware.GetUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Get user stats
	query := `
		SELECT user_id, total_xp, level, current_streak, longest_streak, total_workouts, last_workout_date
		FROM user_stats 
		WHERE user_id = $1
	`
	
	var stats UserStatsResponse
	err := h.db.QueryRow(query, userID).Scan(
		&stats.UserID, &stats.TotalXP, &stats.Level, &stats.CurrentStreak,
		&stats.LongestStreak, &stats.TotalWorkouts, &stats.LastWorkoutDate,
	)
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch stats"})
		return
	}

	// Calculate XP needed for next level
	nextLevel := stats.Level + 1
	stats.NextLevelXP = int64(nextLevel * nextLevel * 100)
	
	// Calculate progress to next level
	currentLevelXP := int64(stats.Level * stats.Level * 100)
	if stats.NextLevelXP > currentLevelXP {
		stats.ProgressToNext = float64(stats.TotalXP-currentLevelXP) / float64(stats.NextLevelXP-currentLevelXP)
	} else {
		stats.ProgressToNext = 0
	}

	c.JSON(http.StatusOK, stats)
}
