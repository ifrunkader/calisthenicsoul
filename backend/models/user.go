package models

import (
	"database/sql/driver"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
)

// User represents a user in the system
type User struct {
	ID           uuid.UUID `json:"id" db:"id"`
	Email        string    `json:"email" db:"email"`
	PasswordHash string    `json:"-" db:"password_hash"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// UserProfile represents user's physical profile
type UserProfile struct {
	UserID        uuid.UUID `json:"user_id" db:"user_id"`
	Age           *int      `json:"age" db:"age"`
	HeightCm      *float64  `json:"height_cm" db:"height_cm"`
	WeightKg      *float64  `json:"weight_kg" db:"weight_kg"`
	Goal          string    `json:"goal" db:"goal"`
	FitnessLevel  string    `json:"fitness_level" db:"fitness_level"`
	ActivityLevel float64   `json:"activity_level" db:"activity_level"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

// UserStats represents user's game statistics
type UserStats struct {
	UserID          uuid.UUID  `json:"user_id" db:"user_id"`
	TotalXP         int64      `json:"total_xp" db:"total_xp"`
	Level           int        `json:"level" db:"level"`
	CurrentStreak   int        `json:"current_streak" db:"current_streak"`
	LongestStreak   int        `json:"longest_streak" db:"longest_streak"`
	TotalWorkouts   int        `json:"total_workouts" db:"total_workouts"`
	LastWorkoutDate *time.Time `json:"last_workout_date" db:"last_workout_date"`
	CreatedAt       time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at" db:"updated_at"`
}

// Workout represents an exercise
type Workout struct {
	ID            uuid.UUID   `json:"id" db:"id"`
	Name          string      `json:"name" db:"name"`
	Description   string      `json:"description" db:"description"`
	Category      string      `json:"category" db:"category"`
	LevelRequired int         `json:"level_required" db:"level_required"`
	MuscleGroups  StringArray `json:"muscle_groups" db:"muscle_groups"`
	Instructions  string      `json:"instructions" db:"instructions"`
	VideoURL      string      `json:"video_url" db:"video_url"`
	IsActive      bool        `json:"is_active" db:"is_active"`
	CreatedAt     time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at" db:"updated_at"`
}

// WorkoutLog represents a logged workout session
type WorkoutLog struct {
	ID               uuid.UUID `json:"id" db:"id"`
	UserID           uuid.UUID `json:"user_id" db:"user_id"`
	WorkoutID        uuid.UUID `json:"workout_id" db:"workout_id"`
	Sets             int       `json:"sets" db:"sets"`
	Reps             int       `json:"reps" db:"reps"`
	WeightKg         float64   `json:"weight_kg" db:"weight_kg"`
	DurationSeconds  *int      `json:"duration_seconds" db:"duration_seconds"`
	RestSeconds      int       `json:"rest_seconds" db:"rest_seconds"`
	Notes            string    `json:"notes" db:"notes"`
	XPGained         int       `json:"xp_gained" db:"xp_gained"`
	IsPersonalRecord bool      `json:"is_personal_record" db:"is_personal_record"`
	CreatedAt        time.Time `json:"created_at" db:"created_at"`
}

// StringArray is a custom type for handling PostgreSQL arrays
type StringArray []string

// Value implements driver.Valuer interface
func (a StringArray) Value() (driver.Value, error) {
	if len(a) == 0 {
		return "{}", nil
	}
	return json.Marshal(a)
}

// Scan implements sql.Scanner interface
func (a *StringArray) Scan(value interface{}) error {
	if value == nil {
		*a = StringArray{}
		return nil
	}

	switch v := value.(type) {
	case []byte:
		return json.Unmarshal(v, a)
	case string:
		// Handle PostgreSQL array format like "{chest,shoulders,triceps}"
		if strings.HasPrefix(v, "{") && strings.HasSuffix(v, "}") {
			content := v[1 : len(v)-1]
			if content == "" {
				*a = StringArray{}
				return nil
			}
			*a = strings.Split(content, ",")
			return nil
		}
		return json.Unmarshal([]byte(v), a)
	default:
		*a = StringArray{}
		return nil
	}
}

// Achievement represents a gamified achievement
type Achievement struct {
	ID             uuid.UUID `json:"id" db:"id"`
	Name           string    `json:"name" db:"name"`
	Description    string    `json:"description" db:"description"`
	Icon           string    `json:"icon" db:"icon"`
	ConditionType  string    `json:"condition_type" db:"condition_type"`
	ConditionValue int       `json:"condition_value" db:"condition_value"`
	ConditionOp    string    `json:"condition_operator" db:"condition_operator"`
	XPReward       int       `json:"xp_reward" db:"xp_reward"`
	IsActive       bool      `json:"is_active" db:"is_active"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
}

// UserAchievement represents an unlocked achievement
type UserAchievement struct {
	ID            uuid.UUID `json:"id" db:"id"`
	UserID        uuid.UUID `json:"user_id" db:"user_id"`
	AchievementID uuid.UUID `json:"achievement_id" db:"achievement_id"`
	UnlockedAt    time.Time `json:"unlocked_at" db:"unlocked_at"`
}

// Skill represents an unlockable skill
type Skill struct {
	ID                  uuid.UUID `json:"id" db:"id"`
	Name                string    `json:"name" db:"name"`
	Description         string    `json:"description" db:"description"`
	Icon                string    `json:"icon" db:"icon"`
	RequiredStrengthLvl int       `json:"required_strength_level" db:"required_strength_level"`
	RequiredCoreTime    int       `json:"required_core_time" db:"required_core_time"`
	RequiredPushReps    int       `json:"required_push_reps" db:"required_push_reps"`
	RequiredPullReps    int       `json:"required_pull_reps" db:"required_pull_reps"`
	RequiredLegReps     int       `json:"required_leg_reps" db:"required_leg_reps"`
	RequiredBalanceTime int       `json:"required_balance_time" db:"required_balance_time"`
	Difficulty          string    `json:"difficulty" db:"difficulty"`
	IsActive            bool      `json:"is_active" db:"is_active"`
	CreatedAt           time.Time `json:"created_at" db:"created_at"`
}

// UserSkill represents an unlocked skill
type UserSkill struct {
	ID           uuid.UUID `json:"id" db:"id"`
	UserID       uuid.UUID `json:"user_id" db:"user_id"`
	SkillID      uuid.UUID `json:"skill_id" db:"skill_id"`
	UnlockedAt   time.Time `json:"unlocked_at" db:"unlocked_at"`
	MasteryLevel int       `json:"mastery_level" db:"mastery_level"`
}

// UserNutrition represents user's nutrition targets
type UserNutrition struct {
	UserID              uuid.UUID `json:"user_id" db:"user_id"`
	BMR                 float64   `json:"bmr" db:"bmr"`
	MaintenanceCalories float64   `json:"maintenance_calories" db:"maintenance_calories"`
	TargetCalories      float64   `json:"target_calories" db:"target_calories"`
	ProteinG            float64   `json:"protein_g" db:"protein_g"`
	CarbsG              float64   `json:"carbs_g" db:"carbs_g"`
	FatsG               float64   `json:"fats_g" db:"fats_g"`
	CreatedAt           time.Time `json:"created_at" db:"created_at"`
	UpdatedAt           time.Time `json:"updated_at" db:"updated_at"`
}

// DailyNutritionLog represents daily nutrition tracking
type DailyNutritionLog struct {
	ID               uuid.UUID `json:"id" db:"id"`
	UserID           uuid.UUID `json:"user_id" db:"user_id"`
	Date             time.Time `json:"date" db:"date"`
	CaloriesConsumed float64   `json:"calories_consumed" db:"calories_consumed"`
	ProteinG         float64   `json:"protein_g" db:"protein_g"`
	CarbsG           float64   `json:"carbs_g" db:"carbs_g"`
	FatsG            float64   `json:"fats_g" db:"fats_g"`
	WaterMl          float64   `json:"water_ml" db:"water_ml"`
	Notes            string    `json:"notes" db:"notes"`
	CreatedAt        time.Time `json:"created_at" db:"created_at"`
}
