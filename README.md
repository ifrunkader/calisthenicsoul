# 🏋️ Calisthenicsoul

Gamified calisthenics progression system where users level up strength and unlock skills like an RPG.

## 🎯 Core Concept
Transform fitness progression into an RPG-like experience where users:
- Gain XP from workouts
- Level up and unlock new exercises
- Build streaks and earn achievements
- Unlock anime-inspired skills (Crow Pose, Handstands, etc.)

## 🏗️ Architecture

### Backend (Go)
- **Framework**: Gin
- **Database**: PostgreSQL
- **Auth**: JWT tokens
- **API**: REST

### Frontend (Next.js)
- **Framework**: Next.js with React
- **Styling**: Tailwind CSS
- **State**: React hooks + context

## 📊 Database Schema

### Core Tables
- `users` - Authentication
- `user_profiles` - Physical stats & goals
- `workouts` - Exercise library
- `workout_logs` - User workout history
- `user_stats` - XP, level, streaks
- `achievements` - Gamification rewards
- `skills` - Unlockable abilities

## 🎮 Game Mechanics

### XP System
- 1 rep = 1 XP
- Bonuses: first workout, streaks, PRs
- Level formula: `100 * level^2`

### Progression Trees
Example Push Progression:
1. Knee pushups → Regular pushups
2. Regular pushups → Diamond pushups  
3. Diamond pushups → Archer pushups
4. Archer pushups → Pseudo planche pushups

### Skill Unlock System
Skills like Crow Pose require:
- Strength level (e.g., 20 pushups)
- Core endurance (e.g., 30s plank)
- Balance (e.g., 20s hollow hold)

## 🚀 Getting Started

### Backend
```bash
cd backend
go mod init calisthenicsoul
go run main.go
```

### Frontend
```bash
cd frontend
npm install
npm run dev
```

## 📅 Development Roadmap

### Week 1: Foundation
- [x] Project structure
- [ ] Auth system
- [ ] Database schema
- [ ] User profiles

### Week 2: Core Features
- [ ] Workout logging
- [ ] XP calculation
- [ ] Basic dashboard

### Week 3: Gamification
- [ ] Skill unlocks
- [ ] Achievements
- [ ] Streak system

### Week 4: Polish
- [ ] Nutrition calculator
- [ ] UI improvements
- [ ] Deployment

## 🎯 Target User
Beginners, underweight individuals, and anime-physique enthusiasts looking for structured progression.

## 🔮 Future Features
- Anime-themed rank titles (Civilian → Hunter → Special Grade)
- PvP weekly challenges
- AI posture feedback
- Mobile app
- Subscription model
