package models

import (
	"encoding/json"
	"testing"
	"time"
)

func TestUserJSONExcludesPasswordHash(t *testing.T) {
	u := User{
		ID:           1,
		Email:        "test@example.com",
		Username:     "tester",
		PasswordHash: "secret-hash",
		CreatedAt:    time.Now(),
	}

	data, err := json.Marshal(u)
	if err != nil {
		t.Fatalf("failed to marshal User: %v", err)
	}

	var out map[string]interface{}
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("failed to unmarshal User JSON: %v", err)
	}

	if _, exists := out["PasswordHash"]; exists {
		t.Error("PasswordHash should never be serialized to JSON")
	}
	if _, exists := out["password_hash"]; exists {
		t.Error("password_hash should never be serialized to JSON")
	}
	if out["email"] != "test@example.com" {
		t.Errorf("expected email field to round-trip correctly, got %v", out["email"])
	}
}

func TestSessionFields(t *testing.T) {
	exp := time.Now().Add(time.Hour)
	s := Session{
		ID:        "some-uuid",
		UserID:    42,
		ExpiresAt: exp,
	}

	if s.ID != "some-uuid" {
		t.Errorf("expected ID to be set correctly, got %s", s.ID)
	}
	if s.UserID != 42 {
		t.Errorf("expected UserID 42, got %d", s.UserID)
	}
	if !s.ExpiresAt.Equal(exp) {
		t.Error("expected ExpiresAt to match what was set")
	}
}

func TestPostJSONFieldNames(t *testing.T) {
	p := Post{
		ID:       1,
		Title:    "Hello",
		Content:  "World",
		AuthorID: 5,
		Author:   "kahenda",
		Categories: []Category{
			{ID: 1, Name: "General"},
		},
		Likes:        3,
		Dislikes:     1,
		CommentCount: 2,
	}

	data, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("failed to marshal Post: %v", err)
	}

	var out map[string]interface{}
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("failed to unmarshal Post JSON: %v", err)
	}

	expectedKeys := []string{"id", "title", "content", "author_id", "author", "categories", "likes", "dislikes", "comment_count"}
	for _, key := range expectedKeys {
		if _, exists := out[key]; !exists {
			t.Errorf("expected JSON key %q to exist in serialized Post", key)
		}
	}
}

func TestPostWithDetailsEmbedsPost(t *testing.T) {
	pwd := PostWithDetails{
		Post: Post{
			ID:    1,
			Title: "Embedded test",
		},
		IsLikedByUser:    true,
		IsDislikedByUser: false,
	}

	if pwd.ID != 1 {
		t.Errorf("expected embedded Post.ID to be accessible, got %d", pwd.ID)
	}
	if pwd.Title != "Embedded test" {
		t.Errorf("expected embedded Post.Title to be accessible, got %s", pwd.Title)
	}
	if !pwd.IsLikedByUser {
		t.Error("expected IsLikedByUser to be true")
	}
	if pwd.IsDislikedByUser {
		t.Error("expected IsDislikedByUser to be false")
	}
}

func TestCommentFields(t *testing.T) {
	c := Comment{
		ID:         1,
		PostID:     2,
		UserID:     3,
		Content:    "nice post",
		AuthorName: "kahenda",
		Likes:      1,
		Dislikes:   0,
	}

	if c.Content != "nice post" {
		t.Errorf("expected content 'nice post', got %s", c.Content)
	}
	if c.AuthorName != "kahenda" {
		t.Errorf("expected author name 'kahenda', got %s", c.AuthorName)
	}
}

func TestReactionTypeConstants(t *testing.T) {
	if Like != 1 {
		t.Errorf("expected Like to equal 1, got %d", Like)
	}
	if Dislike != -1 {
		t.Errorf("expected Dislike to equal -1, got %d", Dislike)
	}

	r := Reaction{
		ID:         1,
		UserID:     10,
		TargetType: "post",
		TargetID:   99,
		Type:       Like,
	}

	if r.Type != Like {
		t.Errorf("expected reaction Type to be Like, got %d", r.Type)
	}
}
