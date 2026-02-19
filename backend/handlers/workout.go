package handlers

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"calisthenicsoul/config"
	"calisthenicsoul/middleware"
	"calisthenicsoul/models"
)

type WorkoutHandler struct {
	db *config.Database
}

type WorkoutLogRequest struct {
	WorkoutID       uuid.UUID `json:"workout_id" binding:"required"`
	Sets            int       `json:"sets" binding:"required,min=1"`
	Reps            int       `json:"reps" binding:"required,min=1"`
	WeightKg        float64   `json:"weight_kg"`
	DurationSeconds *int      `json:"duration_seconds"`
	RestSeconds     int       `json:"rest_seconds"`
	Notes           string    `json:"notes"`
}

func NewWorkoutHandler(db *config.Database) *WorkoutHandler {
	return &WorkoutHandler{db: db}
}

// GetWorkouts retrieves all available workouts
func (h *WorkoutHandler) GetWorkouts(c *gin.Context) {
	query := `
		SELECT id, name, description, category, level_required, muscle_groups, instructions, video_url, is_active, created_at, updated_at
		FROM workouts 
		WHERE is_active = true
		ORDER BY category, level_required, name
	`

	rows, err := h.db.Query(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch workouts"})
		return
	}
	defer rows.Close()

	var workouts []models.Workout
	for rows.Next() {
		var workout models.Workout
		err := rows.Scan(
			&workout.ID, &workout.Name, &workout.Description, &workout.Category,
			&workout.LevelRequired, &workout.MuscleGroups, &workout.Instructions,
			&workout.VideoURL, &workout.IsActive, &workout.CreatedAt, &workout.UpdatedAt,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to scan workout: " + err.Error()})
			return
		}
		workouts = append(workouts, workout)
	}

	if err = rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error iterating workouts"})
		return
	}

	c.JSON(http.StatusOK, workouts)
}

// LogWorkout logs a workout session for the user
func (h *WorkoutHandler) LogWorkout(c *gin.Context) {
	userID := middleware.GetUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req WorkoutLogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate workout exists
	var workoutExists bool
	err := h.db.QueryRow("SELECT EXISTS(SELECT 1 FROM workouts WHERE id = $1 AND is_active = true)", req.WorkoutID).Scan(&workoutExists)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to validate workout"})
		return
	}
	if !workoutExists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid workout ID"})
		return
	}

	// Calculate XP (1 rep = 1 XP, bonus for sets)
	xpGained := req.Sets * req.Reps

	// Check for personal record
	var isPersonalRecord bool = false
	var bestReps, bestSets int
	prQuery := `
		SELECT COALESCE(MAX(reps), 0), COALESCE(MAX(sets), 0)
		FROM workout_logs 
		WHERE user_id = $1 AND workout_id = $2
	`
	err = h.db.QueryRow(prQuery, userID, req.WorkoutID).Scan(&bestReps, &bestSets)
	if err == nil {
		if req.Reps > bestReps || (req.Reps == bestReps && req.Sets > bestSets) {
			isPersonalRecord = true
			xpGained += 50 // Bonus XP for PR
		}
	}

	// Log the workout
	logQuery := `
		INSERT INTO workout_logs (user_id, workout_id, sets, reps, weight_kg, duration_seconds, rest_seconds, notes, xp_gained, is_personal_record, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, CURRENT_TIMESTAMP)
		RETURNING id, created_at
	`

	var logID uuid.UUID
	var createdAt time.Time
	err = h.db.QueryRow(logQuery, userID, req.WorkoutID, req.Sets, req.Reps, req.WeightKg, req.DurationSeconds, req.RestSeconds, req.Notes, xpGained, isPersonalRecord).Scan(&logID, &createdAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to log workout"})
		return
	}

	// Update user stats
	go h.updateUserStats(userID, xpGained)

	// Return the logged workout
	response := map[string]interface{}{
		"id":                 logID,
		"user_id":            uuid.MustParse(userID),
		"workout_id":         req.WorkoutID,
		"sets":               req.Sets,
		"reps":               req.Reps,
		"weight_kg":          req.WeightKg,
		"duration_seconds":   req.DurationSeconds,
		"rest_seconds":       req.RestSeconds,
		"notes":              req.Notes,
		"xp_gained":          xpGained,
		"is_personal_record": isPersonalRecord,
		"created_at":         createdAt,
	}

	c.JSON(http.StatusCreated, response)
}

// GetWorkoutHistory retrieves user's workout history
func (h *WorkoutHandler) GetWorkoutHistory(c *gin.Context) {
	userID := middleware.GetUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Parse pagination parameters
	page := 1
	limit := 20
	if p := c.Query("page"); p != "" {
		if parsed, err := parseInt(p); err == nil && parsed > 0 {
			page = parsed
		}
	}
	if l := c.Query("limit"); l != "" {
		if parsed, err := parseInt(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}

	offset := (page - 1) * limit

	query := `
		SELECT wl.id, wl.workout_id, wl.sets, wl.reps, wl.weight_kg, wl.duration_seconds, wl.rest_seconds, wl.notes, wl.xp_gained, wl.is_personal_record, wl.created_at,
			   w.name, w.category, w.level_required
		FROM workout_logs wl
		JOIN workouts w ON wl.workout_id = w.id
		WHERE wl.user_id = $1
		ORDER BY wl.created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := h.db.Query(query, userID, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch workout history"})
		return
	}
	defer rows.Close()

	var logs []map[string]interface{}
	for rows.Next() {
		var log models.WorkoutLog
		var workoutName, category string
		var levelRequired int

		err := rows.Scan(
			&log.ID, &log.WorkoutID, &log.Sets, &log.Reps, &log.WeightKg,
			&log.DurationSeconds, &log.RestSeconds, &log.Notes, &log.XPGained,
			&log.IsPersonalRecord, &log.CreatedAt, &workoutName, &category, &levelRequired,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to scan workout log"})
			return
		}

		logs = append(logs, map[string]interface{}{
			"id":                 log.ID,
			"workout_id":         log.WorkoutID,
			"workout_name":       workoutName,
			"category":           category,
			"level_required":     levelRequired,
			"sets":               log.Sets,
			"reps":               log.Reps,
			"weight_kg":          log.WeightKg,
			"duration_seconds":   log.DurationSeconds,
			"rest_seconds":       log.RestSeconds,
			"notes":              log.Notes,
			"xp_gained":          log.XPGained,
			"is_personal_record": log.IsPersonalRecord,
			"created_at":         log.CreatedAt,
		})
	}

	if err = rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error iterating workout logs"})
		return
	}

	// Get total count for pagination
	var total int
	countQuery := "SELECT COUNT(*) FROM workout_logs WHERE user_id = $1"
	h.db.QueryRow(countQuery, userID).Scan(&total)

	response := map[string]interface{}{
		"logs": logs,
		"pagination": map[string]interface{}{
			"page":  page,
			"limit": limit,
			"total": total,
			"pages": (total + limit - 1) / limit,
		},
	}

	c.JSON(http.StatusOK, response)
}

// updateUserStats updates user's total XP and level
func (h *WorkoutHandler) updateUserStats(userID string, xpGained int) {
	// Update total XP
	updateQuery := `
		UPDATE user_stats 
		SET total_xp = total_xp + $1,
			total_workouts = total_workouts + 1,
			last_workout_date = CURRENT_TIMESTAMP,
			updated_at = CURRENT_TIMESTAMP
		WHERE user_id = $2
	`
	_, err := h.db.Exec(updateQuery, xpGained, userID)
	if err != nil {
		return
	}

	// Calculate new level (100 * level^2 formula)
	var totalXP int64
	err = h.db.QueryRow("SELECT total_xp FROM user_stats WHERE user_id = $1", userID).Scan(&totalXP)
	if err != nil {
		return
	}

	newLevel := calculateLevel(totalXP)

	// Update level if changed
	levelUpdateQuery := `
		UPDATE user_stats 
		SET level = $1, updated_at = CURRENT_TIMESTAMP
		WHERE user_id = $2 AND level != $1
	`
	h.db.Exec(levelUpdateQuery, newLevel, userID)
}

// calculateLevel calculates level based on total XP using the formula 100 * level^2
func calculateLevel(totalXP int64) int {
	level := 1
	for (level+1)*(level+1)*100 <= int(totalXP) {
		level++
	}
	return level
}

// Helper function to parse int
func parseInt(s string) (int, error) {
	var i int
	_, err := fmt.Sscanf(s, "%d", &i)
	return i, err
}
