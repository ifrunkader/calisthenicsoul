'use client'

import { useState, useEffect } from 'react'
import { useRouter } from 'next/navigation'
import { workoutService } from '@/lib/workout'
import { Workout } from '@/types/workout'
import { Button } from '@/components/ui/Button'
import { Input } from '@/components/ui/Input'

export default function WorkoutsPage() {
  const [workouts, setWorkouts] = useState<Workout[]>([])
  const [loading, setLoading] = useState(true)
  const [selectedWorkout, setSelectedWorkout] = useState<Workout | null>(null)
  const [showLogForm, setShowLogForm] = useState(false)
  const router = useRouter()

  const [logForm, setLogForm] = useState({
    sets: 1,
    reps: 1,
    weight_kg: 0,
    rest_seconds: 60,
    notes: '',
  })

  useEffect(() => {
    fetchWorkouts()
  }, [])

  const fetchWorkouts = async () => {
    try {
      const data = await workoutService.getWorkouts()
      setWorkouts(data)
    } catch (error) {
      console.error('Failed to fetch workouts:', error)
    } finally {
      setLoading(false)
    }
  }

  const handleStartWorkout = (workout: Workout) => {
    setSelectedWorkout(workout)
    setShowLogForm(true)
  }

  const handleSubmitWorkout = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!selectedWorkout) return

    try {
      await workoutService.logWorkout({
        workout_id: selectedWorkout.id,
        sets: logForm.sets,
        reps: logForm.reps,
        weight_kg: logForm.weight_kg || undefined,
        rest_seconds: logForm.rest_seconds,
        notes: logForm.notes || undefined,
      })

      // Reset form
      setShowLogForm(false)
      setSelectedWorkout(null)
      setLogForm({
        sets: 1,
        reps: 1,
        weight_kg: 0,
        rest_seconds: 60,
        notes: '',
      })

      // Redirect to dashboard to see the result
      router.push('/dashboard')
    } catch (error) {
      console.error('Failed to log workout:', error)
    }
  }

  const getCategoryColor = (category: string) => {
    switch (category) {
      case 'push': return 'bg-blue-100 text-blue-800'
      case 'pull': return 'bg-green-100 text-green-800'
      case 'core': return 'bg-yellow-100 text-yellow-800'
      case 'legs': return 'bg-purple-100 text-purple-800'
      case 'cardio': return 'bg-red-100 text-red-800'
      default: return 'bg-gray-100 text-gray-800'
    }
  }

  if (loading) {
    return (
      <div className="min-h-screen bg-gray-50 flex items-center justify-center">
        <div className="text-lg">Loading workouts...</div>
      </div>
    )
  }

  return (
    <div className="min-h-screen bg-gray-50 py-8">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="mb-8">
          <h1 className="text-3xl font-bold text-gray-900">Workouts</h1>
          <p className="mt-2 text-gray-600">Choose a workout to start training</p>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
          {workouts.map((workout) => (
            <div key={workout.id} className="bg-white rounded-lg shadow-md p-6">
              <div className="flex justify-between items-start mb-4">
                <h3 className="text-xl font-semibold text-gray-900">{workout.name}</h3>
                <span className={`px-2 py-1 rounded-full text-xs font-medium ${getCategoryColor(workout.category)}`}>
                  {workout.category}
                </span>
              </div>
              
              <p className="text-gray-600 mb-4">{workout.description}</p>
              
              <div className="mb-4">
                <div className="flex items-center text-sm text-gray-500 mb-2">
                  <span className="font-medium">Level:</span>
                  <span className="ml-2">{workout.level_required}</span>
                </div>
                
                <div className="flex flex-wrap gap-1">
                  {workout.muscle_groups.map((muscle, index) => (
                    <span key={index} className="px-2 py-1 bg-gray-100 text-gray-700 rounded text-xs">
                      {muscle}
                    </span>
                  ))}
                </div>
              </div>

              {workout.instructions && (
                <div className="mb-4">
                  <h4 className="text-sm font-medium text-gray-700 mb-1">Instructions:</h4>
                  <p className="text-sm text-gray-600">{workout.instructions}</p>
                </div>
              )}

              <Button
                onClick={() => handleStartWorkout(workout)}
                className="w-full"
              >
                Start Workout
              </Button>
            </div>
          ))}
        </div>

        {workouts.length === 0 && (
          <div className="text-center py-12">
            <p className="text-gray-500">No workouts available yet.</p>
          </div>
        )}
      </div>

      {/* Workout Log Modal */}
      {showLogForm && selectedWorkout && (
        <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center p-4 z-50">
          <div className="bg-white rounded-lg max-w-md w-full p-6">
            <h2 className="text-2xl font-bold mb-4">Log Workout: {selectedWorkout.name}</h2>
            
            <form onSubmit={handleSubmitWorkout} className="space-y-4">
              <div className="grid grid-cols-2 gap-4">
                <Input
                  label="Sets"
                  type="number"
                  min="1"
                  value={logForm.sets}
                  onChange={(e: React.ChangeEvent<HTMLInputElement>) => setLogForm(prev => ({ ...prev, sets: parseInt(e.target.value) || 1 }))}
                  required
                />
                
                <Input
                  label="Reps"
                  type="number"
                  min="1"
                  value={logForm.reps}
                  onChange={(e: React.ChangeEvent<HTMLInputElement>) => setLogForm(prev => ({ ...prev, reps: parseInt(e.target.value) || 1 }))}
                  required
                />
              </div>

              <Input
                label="Weight (kg)"
                type="number"
                min="0"
                step="0.5"
                value={logForm.weight_kg}
                onChange={(e: React.ChangeEvent<HTMLInputElement>) => setLogForm(prev => ({ ...prev, weight_kg: parseFloat(e.target.value) || 0 }))}
              />

              <Input
                label="Rest (seconds)"
                type="number"
                min="0"
                value={logForm.rest_seconds}
                onChange={(e: React.ChangeEvent<HTMLInputElement>) => setLogForm(prev => ({ ...prev, rest_seconds: parseInt(e.target.value) || 60 }))}
              />

              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Notes (optional)
                </label>
                <textarea
                  value={logForm.notes}
                  onChange={(e: React.ChangeEvent<HTMLTextAreaElement>) => setLogForm(prev => ({ ...prev, notes: e.target.value }))}
                  className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                  rows={3}
                />
              </div>

              <div className="flex gap-3 pt-4">
                <Button
                  type="button"
                  onClick={() => setShowLogForm(false)}
                  variant="secondary"
                  className="flex-1"
                >
                  Cancel
                </Button>
                <Button
                  type="submit"
                  className="flex-1"
                >
                  Log Workout
                </Button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  )
}
