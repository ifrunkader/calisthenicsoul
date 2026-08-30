'use client';

import { useAuth } from '@/contexts/AuthContext';
import { Button } from '@/components/ui/Button';
import Link from 'next/link';

export default function Home() {
  const { isAuthenticated, user } = useAuth();

  if (isAuthenticated) {
    return (
      <div className="min-h-screen bg-gray-50 flex items-center justify-center">
        <div className="text-center">
          <h1 className="text-4xl font-bold text-gray-900 mb-4">Welcome back, {user?.email}!</h1>
          <p className="text-lg text-gray-600 mb-8">Ready to continue your fitness journey?</p>
          <Link href="/dashboard">
            <Button size="lg">Go to Dashboard</Button>
          </Link>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-gradient-to-br from-blue-50 to-indigo-100">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-12">
        <div className="text-center">
          <div className="flex justify-center mb-8">
            <div className="h-20 w-20 flex items-center justify-center rounded-full bg-blue-600">
              <span className="text-3xl">💪</span>
            </div>
          </div>
          
          <h1 className="text-4xl md:text-6xl font-bold text-gray-900 mb-6">
            Calisthenicsoul
          </h1>
          
          <p className="text-xl md:text-2xl text-gray-600 mb-8 max-w-3xl mx-auto">
            Level up your strength and unlock skills like an RPG with gamified calisthenics training
          </p>

          <div className="flex flex-col sm:flex-row gap-4 justify-center mb-16">
            <Link href="/auth/register">
              <Button size="lg" className="w-full sm:w-auto">
                Start Your Journey
              </Button>
            </Link>
            <Link href="/auth/login">
              <Button variant="outline" size="lg" className="w-full sm:w-auto">
                Sign In
              </Button>
            </Link>
          </div>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-3 gap-8 mt-16">
          <div className="text-center">
            <div className="h-16 w-16 flex items-center justify-center rounded-full bg-blue-100 mx-auto mb-4">
              <span className="text-2xl">⚔️</span>
            </div>
            <h3 className="text-xl font-semibold text-gray-900 mb-2">Level Up System</h3>
            <p className="text-gray-600">Gain XP from workouts and unlock new exercises as you progress</p>
          </div>

          <div className="text-center">
            <div className="h-16 w-16 flex items-center justify-center rounded-full bg-blue-100 mx-auto mb-4">
              <span className="text-2xl">🏆</span>
            </div>
            <h3 className="text-xl font-semibold text-gray-900 mb-2">Achievements</h3>
            <p className="text-gray-600">Earn badges and rewards for reaching milestones and maintaining streaks</p>
          </div>

          <div className="text-center">
            <div className="h-16 w-16 flex items-center justify-center rounded-full bg-blue-100 mx-auto mb-4">
              <span className="text-2xl">🦅</span>
            </div>
            <h3 className="text-xl font-semibold text-gray-900 mb-2">Skill Mastery</h3>
            <p className="text-gray-600">Unlock anime-inspired skills like Crow Pose, Handstands, and Planche</p>
          </div>
        </div>

        <div className="mt-16 bg-white rounded-lg shadow-lg p-8">
          <h2 className="text-2xl font-bold text-gray-900 mb-6 text-center">How It Works</h2>
          <div className="grid grid-cols-1 md:grid-cols-4 gap-6">
            <div className="text-center">
              <div className="h-12 w-12 flex items-center justify-center rounded-full bg-blue-600 text-white mx-auto mb-3">
                <span className="font-bold">1</span>
              </div>
              <h4 className="font-semibold text-gray-900 mb-2">Sign Up</h4>
              <p className="text-sm text-gray-600">Create your free account and set your fitness goals</p>
            </div>
            <div className="text-center">
              <div className="h-12 w-12 flex items-center justify-center rounded-full bg-blue-600 text-white mx-auto mb-3">
                <span className="font-bold">2</span>
              </div>
              <h4 className="font-semibold text-gray-900 mb-2">Log Workouts</h4>
              <p className="text-sm text-gray-600">Track your exercises and earn XP for every rep</p>
            </div>
            <div className="text-center">
              <div className="h-12 w-12 flex items-center justify-center rounded-full bg-blue-600 text-white mx-auto mb-3">
                <span className="font-bold">3</span>
              </div>
              <h4 className="font-semibold text-gray-900 mb-2">Level Up</h4>
              <p className="text-sm text-gray-600">Progress through levels and unlock new exercises</p>
            </div>
            <div className="text-center">
              <div className="h-12 w-12 flex items-center justify-center rounded-full bg-blue-600 text-white mx-auto mb-3">
                <span className="font-bold">4</span>
              </div>
              <h4 className="font-semibold text-gray-900 mb-2">Master Skills</h4>
              <p className="text-sm text-gray-600">Unlock advanced calisthenics skills and achievements</p>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
