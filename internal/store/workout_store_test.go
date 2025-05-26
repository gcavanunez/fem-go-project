package store

import (
	"database/sql"
	"testing"

	_ "github.com/jackc/pgx/v4/stdlib"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestDB(t *testing.T) *sql.DB {
	db, err := sql.Open("pgx", "host=localhost user=postgres dbname=fem_workouts_test port=5432 sslmode=disable")
	if err != nil {
		t.Fatalf("failed to connect to database: %v", err)
	}

	// run migrations
	err = Migrate(db, "../../migrations/")
	if err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}

	_, err = db.Exec("Truncate workouts, workout_entries CASCADE")
	if err != nil {
		t.Fatalf("failed to truncate tables: %v", err)
	}

	return db
}

func TestCreateWorkout(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	store := NewPostgresWorkoutStore(db)
	tests := []struct {
		name    string
		workout *Workout
		wantErr bool
	}{
		{
			name: "valid workout",
			workout: &Workout{
				Title:           "push day",
				Description:     "A workout focused on pushing exercises",
				DurationMinutes: 60,
				CaloriesBurned:  500,
				Entries: []WorkoutEntry{
					{
						ExerciseName: "Bench Press",
						Sets:         4,
						Reps:         IntPtr(10),
						Weight:       FloatPtr(75.0),
						OrderIndex:   1,
					},
				},
			},
			wantErr: false,
		},
		{
			name: "workout with invalid entries",
			workout: &Workout{
				Title:           "full body",
				Description:     "complete workout",
				DurationMinutes: 60,
				CaloriesBurned:  500,
				Entries: []WorkoutEntry{
					{
						ExerciseName: "Plank",
						Sets:         3,
						Reps:         IntPtr(60),
						Notes:        "Hold for 60 seconds",
						OrderIndex:   1,
					},
					{
						ExerciseName:    "Squats",
						Sets:            3,
						Reps:            IntPtr(12),
						DurationSeconds: IntPtr(30), // Invalid: DurationSeconds should not be used with Reps
						Notes:           "Focus on form",
						OrderIndex:      2,
					},
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			createdWorkout, err := store.CreateWorkout(tt.workout)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.workout.Title, createdWorkout.Title)
			assert.Equal(t, tt.workout.Description, createdWorkout.Description)
			assert.Equal(t, tt.workout.DurationMinutes, createdWorkout.DurationMinutes)

			retrievedWorkout, err := store.GetWorkout(int64(createdWorkout.ID))

			require.NoError(t, err)

			assert.Equal(t, createdWorkout.ID, retrievedWorkout.ID)
			assert.Equal(t, len(tt.workout.Entries), len(retrievedWorkout.Entries))

			for i, entry := range tt.workout.Entries {
				assert.Equal(t, entry.ExerciseName, retrievedWorkout.Entries[i].ExerciseName)
				assert.Equal(t, entry.Sets, retrievedWorkout.Entries[i].Sets)
				assert.Equal(t, entry.Reps, retrievedWorkout.Entries[i].Reps)
				assert.Equal(t, entry.Weight, retrievedWorkout.Entries[i].Weight)
				assert.Equal(t, entry.DurationSeconds, retrievedWorkout.Entries[i].DurationSeconds)
				assert.Equal(t, entry.Notes, retrievedWorkout.Entries[i].Notes)
				assert.Equal(t, entry.OrderIndex, retrievedWorkout.Entries[i].OrderIndex)
			}
		})
	}

	// workout := &Workout{
	// 	Title:           "Test Workout",
	// 	Description:     "This is a test workout",
	// 	DurationMinutes: 30,
	// 	CaloriesBurned:  300,
	// }

	// createdWorkout, err := store.CreateWorkout(workout)
	// if err != nil {
	// 	t.Fatalf("failed to create workout: %v", err)
	// }

	// if createdWorkout.ID == 0 {
	// 	t.Error("expected workout ID to be set after creation")
	// }
}

func IntPtr(i int) *int {
	return &i
}

func FloatPtr(f float64) *float64 {
	return &f
}
