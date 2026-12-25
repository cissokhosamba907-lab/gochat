package admin

import (
	"context"
	"testing"
)

type fakeStore struct {
	stats Stats
	users []User
	rooms []Room
	limit int32
}

func (s *fakeStore) Stats(context.Context) (Stats, error) {
	return s.stats, nil
}

func (s *fakeStore) RecentUsers(_ context.Context, limit int32) ([]User, error) {
	s.limit = limit
	return s.users, nil
}

func (s *fakeStore) RecentRooms(_ context.Context, limit int32) ([]Room, error) {
	s.limit = limit
	return s.rooms, nil
}

func TestDashboardBuildsOverview(t *testing.T) {
	store := &fakeStore{
		stats: Stats{Users: 4, Rooms: 2, Messages: 9},
		users: []User{{
			ID: "user-id", Username: "alice", Email: "alice@example.com", IsAdmin: true,
		}},
		rooms: []Room{{
			ID: "room-id", Name: "general", CreatedBy: "alice",
		}},
	}

	result, err := NewService(store).Dashboard(context.Background())
	if err != nil {
		t.Fatalf("get dashboard: %v", err)
	}
	if result.Stats != store.stats {
		t.Errorf("stats = %#v", result.Stats)
	}
	if len(result.RecentUsers) != 1 || result.RecentUsers[0].ID != "user-id" || !result.RecentUsers[0].IsAdmin {
		t.Errorf("recent users = %#v", result.RecentUsers)
	}
	if len(result.RecentRooms) != 1 || result.RecentRooms[0].ID != "room-id" || result.RecentRooms[0].CreatedBy != "alice" {
		t.Errorf("recent rooms = %#v", result.RecentRooms)
	}
	if store.limit != dashboardListLimit {
		t.Errorf("dashboard list limit = %d, want %d", store.limit, dashboardListLimit)
	}
}
