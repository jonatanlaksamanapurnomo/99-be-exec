package sqlite

import (
	"database/sql"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

func setupTestDB(t *testing.T) *sql.DB {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("failed to open test database: %v", err)
	}

	createTableSQL := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		created_at INTEGER NOT NULL,
		updated_at INTEGER NOT NULL
	);`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		t.Fatalf("failed to create test table: %v", err)
	}

	return db
}

func TestUserRepository_Create(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewUserRepository(db)

	tests := []struct {
		name     string
		userName string
		wantErr  bool
	}{
		{
			name:     "success - create user",
			userName: "John Doe",
			wantErr:  false,
		},
		{
			name:     "success - create user with special characters",
			userName: "José García",
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := repo.Create(tt.userName)

			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if user.ID == 0 {
				t.Error("expected user ID to be set")
			}

			if user.Name != tt.userName {
				t.Errorf("expected name %s, got %s", tt.userName, user.Name)
			}

			if user.CreatedAt == 0 {
				t.Error("expected created_at to be set")
			}

			if user.UpdatedAt == 0 {
				t.Error("expected updated_at to be set")
			}
		})
	}
}

func TestUserRepository_GetByID(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewUserRepository(db)

	// Create a test user
	createdUser, err := repo.Create("John Doe")
	if err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}

	tests := []struct {
		name     string
		id       int64
		wantUser bool
		wantErr  bool
	}{
		{
			name:     "success - user found",
			id:       createdUser.ID,
			wantUser: true,
			wantErr:  false,
		},
		{
			name:     "success - user not found",
			id:       9999,
			wantUser: false,
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := repo.GetByID(tt.id)

			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if tt.wantUser && user == nil {
				t.Error("expected user, got nil")
				return
			}

			if !tt.wantUser && user != nil {
				t.Errorf("expected nil user, got %v", user)
				return
			}

			if tt.wantUser {
				if user.ID != tt.id {
					t.Errorf("expected ID %d, got %d", tt.id, user.ID)
				}
				if user.Name != "John Doe" {
					t.Errorf("expected name 'John Doe', got %s", user.Name)
				}
			}
		})
	}
}

func TestUserRepository_GetAll(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewUserRepository(db)

	// Create test users
	for i := 1; i <= 15; i++ {
		_, err := repo.Create("User " + string(rune('A'+i-1)))
		if err != nil {
			t.Fatalf("failed to create test user: %v", err)
		}
	}

	tests := []struct {
		name      string
		pageNum   int
		pageSize  int
		wantCount int
	}{
		{
			name:      "first page with default size",
			pageNum:   1,
			pageSize:  10,
			wantCount: 10,
		},
		{
			name:      "second page",
			pageNum:   2,
			pageSize:  10,
			wantCount: 5,
		},
		{
			name:      "custom page size",
			pageNum:   1,
			pageSize:  5,
			wantCount: 5,
		},
		{
			name:      "page beyond data",
			pageNum:   10,
			pageSize:  10,
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			users, err := repo.GetAll(tt.pageNum, tt.pageSize)

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if len(users) != tt.wantCount {
				t.Errorf("expected %d users, got %d", tt.wantCount, len(users))
			}
		})
	}
}

func TestUserRepository_GetAll_OrderByCreatedAtDesc(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewUserRepository(db)

	// Create users with slight delay simulation (different timestamps)
	user1, _ := repo.Create("First User")
	user2, _ := repo.Create("Second User")
	user3, _ := repo.Create("Third User")

	users, err := repo.GetAll(1, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(users) != 3 {
		t.Fatalf("expected 3 users, got %d", len(users))
	}

	// Most recent should be first (descending order)
	if users[0].ID != user3.ID {
		t.Errorf("expected first user to be ID %d, got %d", user3.ID, users[0].ID)
	}

	if users[1].ID != user2.ID {
		t.Errorf("expected second user to be ID %d, got %d", user2.ID, users[1].ID)
	}

	if users[2].ID != user1.ID {
		t.Errorf("expected third user to be ID %d, got %d", user1.ID, users[2].ID)
	}
}
