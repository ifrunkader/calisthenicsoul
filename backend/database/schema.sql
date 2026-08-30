-- Calisthenicsoul Database Schema
-- PostgreSQL 13+

-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Users table for authentication
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- User profiles with physical stats and goals
CREATE TABLE user_profiles (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    age INTEGER CHECK (age >= 13 AND age <= 120),
    height_cm DECIMAL(5,2) CHECK (height_cm > 0),
    weight_kg DECIMAL(5,2) CHECK (weight_kg > 0),
    goal VARCHAR(20) CHECK (goal IN ('bulk', 'cut', 'maintain')) DEFAULT 'maintain',
    fitness_level VARCHAR(20) CHECK (fitness_level IN ('beginner', 'intermediate', 'advanced')) DEFAULT 'beginner',
    activity_level DECIMAL(3,2) CHECK (activity_level >= 1.2 AND activity_level <= 2.5) DEFAULT 1.5,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Workout library
CREATE TABLE workouts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) NOT NULL,
    description TEXT,
    category VARCHAR(20) CHECK (category IN ('push', 'pull', 'core', 'legs', 'cardio')) NOT NULL,
    level_required INTEGER CHECK (level_required >= 1 AND level_required <= 10) DEFAULT 1,
    muscle_groups TEXT[], -- Array of muscle groups targeted
    instructions TEXT,
    video_url VARCHAR(500),
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Workout progression relationships
CREATE TABLE workout_progressions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    from_workout_id UUID REFERENCES workouts(id) ON DELETE CASCADE,
    to_workout_id UUID REFERENCES workouts(id) ON DELETE CASCADE,
    condition_type VARCHAR(50) CHECK (condition_type IN ('reps', 'time', 'sets', 'weight')) NOT NULL,
    condition_value INTEGER NOT NULL,
    condition_operator VARCHAR(10) CHECK (condition_operator IN ('>=', '=', '<=', '<', '>')) DEFAULT '>=',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(from_workout_id, to_workout_id)
);

-- Workout logs
CREATE TABLE workout_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    workout_id UUID REFERENCES workouts(id) ON DELETE CASCADE,
    sets INTEGER CHECK (sets > 0),
    reps INTEGER CHECK (reps > 0),
    weight_kg DECIMAL(5,2) DEFAULT 0, -- For weighted exercises
    duration_seconds INTEGER, -- For timed exercises
    rest_seconds INTEGER DEFAULT 60,
    notes TEXT,
    xp_gained INTEGER DEFAULT 0,
    is_personal_record BOOLEAN DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- User statistics
CREATE TABLE user_stats (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    total_xp BIGINT DEFAULT 0,
    level INTEGER CHECK (level >= 1) DEFAULT 1,
    current_streak INTEGER DEFAULT 0,
    longest_streak INTEGER DEFAULT 0,
    total_workouts INTEGER DEFAULT 0,
    last_workout_date TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Achievements
CREATE TABLE achievements (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) NOT NULL,
    description TEXT,
    icon VARCHAR(100),
    condition_type VARCHAR(50) CHECK (condition_type IN ('total_xp', 'level', 'streak', 'workouts', 'skill_unlock', 'exercise_mastery')) NOT NULL,
    condition_value INTEGER NOT NULL,
    condition_operator VARCHAR(10) CHECK (condition_operator IN ('>=', '=', '<=', '<', '>')) DEFAULT '>=',
    xp_reward INTEGER DEFAULT 0,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- User achievements
CREATE TABLE user_achievements (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    achievement_id UUID REFERENCES achievements(id) ON DELETE CASCADE,
    unlocked_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, achievement_id)
);

-- Skills (anime-inspired abilities)
CREATE TABLE skills (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) NOT NULL,
    description TEXT,
    icon VARCHAR(100),
    required_strength_level INTEGER DEFAULT 1,
    required_core_time INTEGER DEFAULT 0, -- seconds
    required_push_reps INTEGER DEFAULT 0,
    required_pull_reps INTEGER DEFAULT 0,
    required_leg_reps INTEGER DEFAULT 0,
    required_balance_time INTEGER DEFAULT 0, -- seconds
    difficulty VARCHAR(20) CHECK (difficulty IN ('easy', 'medium', 'hard', 'extreme')) DEFAULT 'medium',
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- User skills
CREATE TABLE user_skills (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    skill_id UUID REFERENCES skills(id) ON DELETE CASCADE,
    unlocked_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    mastery_level INTEGER CHECK (mastery_level >= 1 AND mastery_level <= 5) DEFAULT 1,
    UNIQUE(user_id, skill_id)
);

-- Nutrition tracking
CREATE TABLE user_nutrition (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    bmr DECIMAL(8,2), -- Basal Metabolic Rate
    maintenance_calories DECIMAL(8,2),
    target_calories DECIMAL(8,2), -- Based on goal
    protein_g DECIMAL(6,2),
    carbs_g DECIMAL(6,2),
    fats_g DECIMAL(6,2),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Daily nutrition logs
CREATE TABLE daily_nutrition_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    date DATE NOT NULL,
    calories_consumed DECIMAL(8,2) DEFAULT 0,
    protein_g DECIMAL(6,2) DEFAULT 0,
    carbs_g DECIMAL(6,2) DEFAULT 0,
    fats_g DECIMAL(6,2) DEFAULT 0,
    water_ml DECIMAL(8,2) DEFAULT 0,
    notes TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, date)
);

-- Indexes for performance
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_workout_logs_user_id ON workout_logs(user_id);
CREATE INDEX idx_workout_logs_created_at ON workout_logs(created_at);
CREATE INDEX idx_user_stats_user_id ON user_stats(user_id);
CREATE INDEX idx_user_achievements_user_id ON user_achievements(user_id);
CREATE INDEX idx_user_skills_user_id ON user_skills(user_id);
CREATE INDEX idx_workouts_category ON workouts(category);
CREATE INDEX idx_workouts_level ON workouts(level_required);
CREATE INDEX idx_daily_nutrition_logs_user_date ON daily_nutrition_logs(user_id, date);

-- Triggers for updated_at timestamps
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_user_profiles_updated_at BEFORE UPDATE ON user_profiles
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_workouts_updated_at BEFORE UPDATE ON workouts
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_user_stats_updated_at BEFORE UPDATE ON user_stats
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_user_nutrition_updated_at BEFORE UPDATE ON user_nutrition
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Insert initial data
INSERT INTO workouts (name, description, category, level_required, muscle_groups, instructions) VALUES
('Knee Push-ups', 'Modified push-up for beginners', 'push', 1, ARRAY['chest', 'shoulders', 'triceps'], 'Start on knees, hands shoulder-width apart. Lower chest to floor, push back up.'),
('Regular Push-ups', 'Classic upper body exercise', 'push', 2, ARRAY['chest', 'shoulders', 'triceps'], 'Full push-up position, body straight, lower chest to floor.'),
('Diamond Push-ups', 'Advanced push-up targeting triceps', 'push', 4, ARRAY['triceps', 'chest', 'shoulders'], 'Hands close together forming diamond shape, perform push-up.'),
('Archer Push-ups', 'Unilateral push-up variation', 'push', 5, ARRAY['chest', 'shoulders', 'triceps'], 'One arm extended, other arm performs push-up.'),
('Pull-ups', 'Fundamental pulling exercise', 'pull', 3, ARRAY['lats', 'biceps', 'rhomboids'], 'Pull chin over bar using back and arms.'),
('Chin-ups', 'Pull-up variation with supinated grip', 'pull', 2, ARRAY['biceps', 'lats', 'forearms'], 'Palms facing forward, pull chin over bar.'),
('Plank', 'Core stability exercise', 'core', 1, ARRAY['abs', 'lower back'], 'Hold straight body position on forearms.'),
('Leg Raises', 'Lower abs targeting exercise', 'core', 2, ARRAY['lower abs', 'hip flexors'], 'Lie on back, raise legs to 90 degrees.'),
('Squats', 'Fundamental leg exercise', 'legs', 1, ARRAY['quads', 'glutes', 'hamstrings'], 'Lower body until thighs parallel to floor.'),
('Jump Squats', 'Plyometric leg exercise', 'legs', 3, ARRAY['quads', 'glutes', 'calves'], 'Squat then explode upward into jump.');

INSERT INTO achievements (name, description, condition_type, condition_value, xp_reward) VALUES
('First Workout', 'Complete your first workout', 'workouts', 1, 50),
('Week Warrior', 'Work out 7 days in a row', 'streak', 7, 200),
('Level Up!', 'Reach level 5', 'level', 5, 100),
('XP Master', 'Earn 1000 total XP', 'total_xp', 1000, 150),
('Consistency King', 'Work out for 30 days total', 'workouts', 30, 300);

INSERT INTO skills (name, description, required_strength_level, required_core_time, required_push_reps, difficulty) VALUES
('Crow Pose', 'Basic arm balance skill', 2, 30, 15, 'easy'),
('Handstand', 'Advanced balance skill', 4, 60, 25, 'hard'),
('Planche', 'Extreme strength skill', 8, 120, 50, 'extreme'),
('Front Lever', 'Advanced back strength skill', 6, 90, 30, 'hard'),
('Human Flag', 'Extreme side strength skill', 7, 90, 35, 'extreme');
