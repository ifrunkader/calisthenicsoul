export interface Workout {
  id: string
  name: string
  description: string
  category: 'push' | 'pull' | 'core' | 'legs' | 'cardio'
  level_required: number
  muscle_groups: string[]
  instructions: string
  video_url?: string
  is_active: boolean
  created_at: string
  updated_at: string
}

export interface WorkoutLogRequest {
  workout_id: string
  sets: number
  reps: number
  weight_kg?: number
  duration_seconds?: number
  rest_seconds?: number
  notes?: string
}

export interface WorkoutLog {
  id: string
  user_id: string
  workout_id: string
  workout_name: string
  category: string
  level_required: number
  sets: number
  reps: number
  weight_kg?: number
  duration_seconds?: number
  rest_seconds?: number
  notes?: string
  xp_gained: number
  is_personal_record: boolean
  created_at: string
}
