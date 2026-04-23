package database

import (
    "database/sql"
    "os"
    "testing"
    "forum/backend/utils"
    
    _ "github.com/mattn/go-sqlite3"
)

// Setup test database before running tests
func setupTestDB(t *testing.T) *sql.DB {
    // Use in-memory database for testing
    var err error
    DB, err = sql.Open("sqlite3", ":memory:")
    if err != nil {
        t.Fatalf("Failed to open test database: %v", err)
    }
    
    // Load schema - try different paths
    schemaPaths := []string{"schema.sql", "../database/schema.sql", "database/schema.sql"}
    var schema []byte
    for _, path := range schemaPaths {
        schema, err = os.ReadFile(path)
        if err == nil {
            break
        }
    }
    if err != nil {
        t.Fatalf("Failed to read schema: %v", err)
    }
    
    _, err = DB.Exec(string(schema))
    if err != nil {
        t.Fatalf("Failed to create schema: %v", err)
    }
    
    return DB
}

// Clean up after tests
func teardownTestDB() {
    if DB != nil {
        DB.Close()
        DB = nil
    }
}

// Helper to create a test user
func createTestUser(t *testing.T, email, username string) int {
    hashedPwd, err := utils.HashPassword("test123")
    if err != nil {
        t.Fatalf("Failed to hash password: %v", err)
    }
    userID, err := CreateUser(email, username, hashedPwd)
    if err != nil {
        t.Fatalf("Failed to create test user: %v", err)
    }
    return int(userID)
}

// Helper to create a test category
func createTestCategory(t *testing.T, name string) int {
    categoryID, err := CreateCategory(name)
    if err != nil {
        t.Fatalf("Failed to create test category: %v", err)
    }
    return int(categoryID)
}

// Test basic database connection
func TestDatabaseConnection(t *testing.T) {
    setupTestDB(t)
    defer teardownTestDB()
    
    if DB == nil {
        t.Fatal("Database connection is nil")
    }
    
    // Verify tables exist
    tables := []string{"users", "sessions", "categories", "posts", "comments", "post_votes", "comment_votes"}
    for _, table := range tables {
        var count int
        err := DB.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&count)
        if err != nil {
            t.Errorf("Failed to check table %s: %v", table, err)
        }
        if count == 0 {
            t.Errorf("Table %s does not exist", table)
        } else {
            t.Logf("✓ Table %s exists", table)
        }
    }
}

// Test User Functions
func TestUserFunctions(t *testing.T) {
    setupTestDB(t)
    defer teardownTestDB()
    
    t.Run("CreateUser", func(t *testing.T) {
        userID := createTestUser(t, "test1@example.com", "testuser1")
        if userID == 0 {
            t.Error("Expected non-zero user ID")
        }
        t.Logf("✓ Created user with ID: %d", userID)
    })
    
    t.Run("GetUserByEmail", func(t *testing.T) {
        createTestUser(t, "test2@example.com", "testuser2")
        
        user, err := GetUserByEmail("test2@example.com")
        if err != nil {
            t.Fatalf("GetUserByEmail failed: %v", err)
        }
        if user == nil {
            t.Fatal("Expected to find user")
        }
        if user.Email != "test2@example.com" {
            t.Errorf("Expected email test2@example.com, got %s", user.Email)
        }
        t.Logf("✓ Found user by email: %s", user.Email)
    })
    
    t.Run("GetUserByID", func(t *testing.T) {
        userID := createTestUser(t, "test3@example.com", "testuser3")
        
        user, err := GetUserByID(userID)
        if err != nil {
            t.Fatalf("GetUserByID failed: %v", err)
        }
        if user == nil {
            t.Fatal("Expected to find user")
        }
        if user.Username != "testuser3" {
            t.Errorf("Expected username testuser3, got %s", user.Username)
        }
        t.Logf("✓ Found user by ID: %d", user.ID)
    })
    
    t.Run("DuplicateEmail", func(t *testing.T) {
        createTestUser(t, "duplicate@example.com", "user1")
        hashedPwd, _ := utils.HashPassword("test123")
        _, err := CreateUser("duplicate@example.com", "user2", hashedPwd)
        if err == nil {
            t.Error("Should have failed with duplicate email")
        } else {
            t.Logf("✓ Duplicate email correctly rejected: %v", err)
        }
    })
}

// Test Session Functions
func TestSessionFunctions(t *testing.T) {
    setupTestDB(t)
    defer teardownTestDB()
    
    t.Run("CreateAndValidateSession", func(t *testing.T) {
        userID := createTestUser(t, "session@example.com", "sessionuser")
        
        sessionID, err := CreateSession(userID)
        if err != nil {
            t.Fatalf("CreateSession failed: %v", err)
        }
        if sessionID == "" {
            t.Error("Expected non-empty session ID")
        }
        t.Logf("✓ Created session: %s", sessionID)
        
        // Validate session
        uid, valid := ValidateSession(sessionID)
        if !valid {
            t.Error("Session should be valid")
        }
        if uid != userID {
            t.Errorf("Expected user ID %d, got %d", userID, uid)
        }
        t.Logf("✓ Session validated for user: %d", uid)
        
        // Delete session
        err = DeleteSession(sessionID)
        if err != nil {
            t.Fatalf("DeleteSession failed: %v", err)
        }
        
        // Session should be invalid now
        _, valid = ValidateSession(sessionID)
        if valid {
            t.Error("Session should be invalid after deletion")
        }
        t.Log("✓ Session deleted successfully")
    })
}

// Test Category Functions
func TestCategoryFunctions(t *testing.T) {
    setupTestDB(t)
    defer teardownTestDB()
    
    t.Run("CreateAndGetCategories", func(t *testing.T) {
        categories := []string{"Technology", "Sports", "Music", "Politics"}
        for _, cat := range categories {
            id, err := CreateCategory(cat)
            if err != nil {
                t.Fatalf("Failed to create category %s: %v", cat, err)
            }
            t.Logf("✓ Created category: %s (ID: %d)", cat, id)
        }
        
        allCats, err := GetAllCategories()
        if err != nil {
            t.Fatalf("GetAllCategories failed: %v", err)
        }
        if len(allCats) != len(categories) {
            t.Errorf("Expected %d categories, got %d", len(categories), len(allCats))
        }
        t.Logf("✓ Retrieved %d categories", len(allCats))
    })
    
    t.Run("DuplicateCategory", func(t *testing.T) {
        _, err := CreateCategory("Unique")
        if err != nil {
            t.Fatalf("Failed to create category: %v", err)
        }
        _, err = CreateCategory("Unique")
        if err == nil {
            t.Error("Should have failed with duplicate category")
        } else {
            t.Logf("✓ Duplicate category correctly rejected")
        }
    })
}

// Test Post Functions
func TestPostFunctions(t *testing.T) {
    setupTestDB(t)
    defer teardownTestDB()
    
    t.Run("CreateAndGetPost", func(t *testing.T) {
        userID := createTestUser(t, "post@example.com", "postuser")
        catID := createTestCategory(t, "Technology")
        
        postID, err := CreatePost(userID, "Test Post Title", "This is the post content", []int{catID})
        if err != nil {
            t.Fatalf("CreatePost failed: %v", err)
        }
        t.Logf("✓ Created post with ID: %d", postID)
        
        post, err := GetPostByID(int(postID))
        if err != nil {
            t.Fatalf("GetPostByID failed: %v", err)
        }
        if post == nil {
            t.Fatal("Post not found")
        }
        if post.Title != "Test Post Title" {
            t.Errorf("Expected title 'Test Post Title', got '%s'", post.Title)
        }
        t.Logf("✓ Retrieved post: %s", post.Title)
    })
}

// Test Comment Functions
func TestCommentFunctions(t *testing.T) {
    setupTestDB(t)
    defer teardownTestDB()
    
    t.Run("CreateAndGetComments", func(t *testing.T) {
        userID := createTestUser(t, "comment@example.com", "commentuser")
        catID := createTestCategory(t, "Comments")
        
        postID, err := CreatePost(userID, "Post with comments", "Content", []int{catID})
        if err != nil {
            t.Fatalf("Failed to create post: %v", err)
        }
        
        commentID, err := CreateComment(int(postID), userID, "Test comment")
        if err != nil {
            t.Fatalf("CreateComment failed: %v", err)
        }
        t.Logf("✓ Created comment with ID: %d", commentID)
        
        comments, err := GetCommentsByPostID(int(postID))
        if err != nil {
            t.Fatalf("GetCommentsByPostID failed: %v", err)
        }
        if len(comments) != 1 {
            t.Errorf("Expected 1 comment, got %d", len(comments))
        }
        t.Logf("✓ Retrieved %d comments", len(comments))
    })
}

// Test Vote Functions
func TestVoteFunctions(t *testing.T) {
    setupTestDB(t)
    defer teardownTestDB()
    
    t.Run("VoteOnPost", func(t *testing.T) {
        userID := createTestUser(t, "vote@example.com", "voteuser")
        catID := createTestCategory(t, "Votes")
        
        postID, err := CreatePost(userID, "Vote test post", "Content", []int{catID})
        if err != nil {
            t.Fatalf("Failed to create post: %v", err)
        }
        
        // Add like
        err = VoteOnPost(userID, int(postID), 1)
        if err != nil {
            t.Fatalf("VoteOnPost (like) failed: %v", err)
        }
        
        likes, dislikes, err := GetPostVoteCount(int(postID))
        if err != nil {
            t.Fatalf("GetPostVoteCount failed: %v", err)
        }
        if likes != 1 {
            t.Errorf("Expected 1 like, got %d", likes)
        }
        t.Logf("✓ Post has %d likes, %d dislikes", likes, dislikes)
        
        // Remove vote
        err = VoteOnPost(userID, int(postID), 0)
        if err != nil {
            t.Fatalf("VoteOnPost (remove) failed: %v", err)
        }
        
        t.Log("✓ Vote removed")
    })
}
