package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/example/stats-project/stats-service/internal/models"
	"github.com/example/stats-project/stats-service/internal/repository"
	"github.com/example/stats-project/stats-service/internal/service"
)



type mockRepo struct {
	counters         repository.Counters
	countersErr      error
	dynamics         []repository.DailyPoint
	dynamicsErr      error
	topEntities      []repository.TopEntry
	topEntitiesErr   error
	topUsers         []repository.TopEntry
	topUsersErr      error
	gotDynamicsAct   models.Action
	gotDynamicsEntty models.EntityType
	gotTopAction     models.Action
}

func (m *mockRepo) InsertEvent(ctx context.Context, e models.Event) error { return nil }
func (m *mockRepo) InsertEventBatch(ctx context.Context, es []models.Event) error {
	return nil
}
func (m *mockRepo) Counters(ctx context.Context, entity models.EntityType, id string) (repository.Counters, error) {
	return m.counters, m.countersErr
}
func (m *mockRepo) Dynamics(ctx context.Context, entity models.EntityType, id string, action models.Action) ([]repository.DailyPoint, error) {
	m.gotDynamicsEntty = entity
	m.gotDynamicsAct = action
	return m.dynamics, m.dynamicsErr
}
func (m *mockRepo) TopEntities(ctx context.Context, entity models.EntityType, action models.Action, limit int) ([]repository.TopEntry, error) {
	m.gotTopAction = action
	return m.topEntities, m.topEntitiesErr
}
func (m *mockRepo) TopUsers(ctx context.Context, entity models.EntityType, action models.Action, limit int) ([]repository.TopEntry, error) {
	m.gotTopAction = action
	return m.topUsers, m.topUsersErr
}
func (m *mockRepo) Close() error { return nil }



func TestParseAction_Posts(t *testing.T) {
	cases := []struct {
		metric string
		want   models.Action
	}{
		{"view", models.ActionView},
		{"views", models.ActionView},
		{"like", models.ActionLike},
		{"likes", models.ActionLike},
		{"comment", models.ActionComment},
		{"comments", models.ActionComment},
	}
	for _, tc := range cases {
		t.Run(tc.metric, func(t *testing.T) {
			got, err := service.ParseAction(models.EntityPost, tc.metric)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestParseAction_Promos(t *testing.T) {
	cases := []struct {
		metric string
		want   models.Action
	}{
		{"view", models.ActionView},
		{"click", models.ActionClick},
		{"clicks", models.ActionClick},
		{"comment", models.ActionComment},
	}
	for _, tc := range cases {
		t.Run(tc.metric, func(t *testing.T) {
			got, err := service.ParseAction(models.EntityPromo, tc.metric)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestParseAction_CrossDomainInvalid(t *testing.T) {
	
	_, err := service.ParseAction(models.EntityPost, "click")
	assert.Error(t, err)

	
	_, err = service.ParseAction(models.EntityPromo, "like")
	assert.Error(t, err)
}

func TestParseAction_UnknownEntity(t *testing.T) {
	_, err := service.ParseAction("reel", "view")
	assert.Error(t, err)
}



func TestService_Counters_PassesThrough(t *testing.T) {
	m := &mockRepo{counters: repository.Counters{Views: 100, Likes: 7}}
	svc := service.New(m)

	got, err := svc.Counters(context.Background(), models.EntityPost, "p-1")
	require.NoError(t, err)
	assert.Equal(t, uint64(100), got.Views)
	assert.Equal(t, uint64(7), got.Likes)
}

func TestService_Counters_RejectsEmptyID(t *testing.T) {
	svc := service.New(&mockRepo{})
	_, err := svc.Counters(context.Background(), models.EntityPost, "")
	assert.Error(t, err)
}

func TestService_Dynamics_WithActionMapping(t *testing.T) {
	now := time.Now()
	m := &mockRepo{
		dynamics: []repository.DailyPoint{
			{Date: now, Count: 3},
		},
	}
	svc := service.New(m)

	got, err := svc.Dynamics(context.Background(), models.EntityPromo, "pr-1", models.ActionClick)
	require.NoError(t, err)
	assert.Len(t, got, 1)
	assert.Equal(t, uint64(3), got[0].Count)
	assert.Equal(t, models.EntityPromo, m.gotDynamicsEntty)
	assert.Equal(t, models.ActionClick, m.gotDynamicsAct)
}

func TestService_TopEntities_MapsMetricToAction(t *testing.T) {
	m := &mockRepo{topEntities: []repository.TopEntry{{ID: "p-1", Count: 50}}}
	svc := service.New(m)

	got, err := svc.TopEntities(context.Background(), models.EntityPost, "likes")
	require.NoError(t, err)
	assert.Len(t, got, 1)
	assert.Equal(t, models.ActionLike, m.gotTopAction)
}

func TestService_TopEntities_RejectsBadMetric(t *testing.T) {
	svc := service.New(&mockRepo{})
	_, err := svc.TopEntities(context.Background(), models.EntityPost, "click")
	assert.Error(t, err, "posts don't have click")
}

func TestService_TopUsers_Errors_Propagate(t *testing.T) {
	m := &mockRepo{topUsersErr: errors.New("db down")}
	svc := service.New(m)
	_, err := svc.TopUsers(context.Background(), models.EntityPromo, "click")
	assert.Error(t, err)
}
