import { Workout, WorkoutLog, WorkoutLogRequest } from '@/types/workout'

const API_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080'

class WorkoutService {
  private getAuthHeaders() {
    const token = localStorage.getItem('token')
    return {
      'Content-Type': 'application/json',
      ...(token && { Authorization: `Bearer ${token}` }),
    }
  }

  async getWorkouts(): Promise<Workout[]> {
    const response = await fetch(`${API_URL}/api/v1/workouts`, {
      headers: this.getAuthHeaders(),
    })

    if (!response.ok) {
      throw new Error('Failed to fetch workouts')
    }

    return response.json()
  }

  async logWorkout(logData: WorkoutLogRequest): Promise<WorkoutLog> {
    const response = await fetch(`${API_URL}/api/v1/workouts/log`, {
      method: 'POST',
      headers: this.getAuthHeaders(),
      body: JSON.stringify(logData),
    })

    if (!response.ok) {
      throw new Error('Failed to log workout')
    }

    return response.json()
  }

  async getWorkoutHistory(page: number = 1, limit: number = 20): Promise<{
    logs: WorkoutLog[]
    pagination: {
      page: number
      limit: number
      total: number
      pages: number
    }
  }> {
    const response = await fetch(
      `${API_URL}/api/v1/workouts/history?page=${page}&limit=${limit}`,
      {
        headers: this.getAuthHeaders(),
      }
    )

    if (!response.ok) {
      throw new Error('Failed to fetch workout history')
    }

    return response.json()
  }
}

export const workoutService = new WorkoutService()
