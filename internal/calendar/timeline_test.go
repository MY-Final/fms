package calendar

import (
	"context"
	"testing"
	"time"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	"fms-go/internal/common/timeline"
)

func TestTimelineRangeFiltersByPermissionAndSorts(t *testing.T) {
	tenantID := int64(7)
	session := &cauth.Session{UserID: 10, TenantID: &tenantID}
	today := timeline.DayStart(time.Now())
	yesterday := today.AddDate(0, 0, -1)
	tomorrow := today.AddDate(0, 0, 1)

	svc := &TimelineService{
		loadPerms: func(ctx context.Context, s *cauth.Session) (map[string]bool, error) {
			return map[string]bool{"asset:item:query": true}, nil
		},
		providers: []timeline.Provider{
			{
				Module: "ASSET", Label: "资产", Perm: "asset:item:query",
				Collect: func(ctx context.Context, from, to time.Time, s *cauth.Session) ([]timeline.Event, error) {
					return []timeline.Event{
						timeline.NewEvent(tomorrow, "ASSET", "ASSET_EXPIRE",
							"权益到期：购物卡", 99, "/assets"),
						timeline.NewEvent(yesterday, "ASSET", "ASSET_PURCHASE",
							"购入：相机", 1, "/assets"),
					}, nil
				},
			},
			{
				Module: "BILL", Label: "周期账单", Perm: "bill:item:query",
				Collect: func(ctx context.Context, from, to time.Time, s *cauth.Session) ([]timeline.Event, error) {
					t.Fatal("没有 bill:item:query 权限时不应查询账单")
					return nil, nil
				},
			},
		},
	}

	result, err := svc.Range(context.Background(), TimelineQueryDTO{
		StartDate: &api.Date{Time: yesterday},
		EndDate:   &api.Date{Time: tomorrow},
	}, session)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(result.Items))
	}
	if result.Items[0].Title != "购入：相机" {
		t.Fatalf("expected date ascending order, got %q first", result.Items[0].Title)
	}
	if !result.Items[0].Past {
		t.Fatal("expected yesterday event to be marked as past")
	}
	if result.Items[1].Past {
		t.Fatal("expected tomorrow event to be marked as not past")
	}
	if len(result.Modules) != 1 || result.Modules[0].Module != "ASSET" {
		t.Fatalf("expected only ASSET module summary, got %+v", result.Modules)
	}
	if result.StartDate != timeline.Key(yesterday) || result.EndDate != timeline.Key(tomorrow) {
		t.Fatalf("unexpected echoed range: %s ~ %s", result.StartDate, result.EndDate)
	}
}

func TestTimelineRangeRequiresTenant(t *testing.T) {
	svc := &TimelineService{}
	if _, err := svc.Range(context.Background(), TimelineQueryDTO{}, nil); err == nil {
		t.Fatal("expected unauthorized error without session")
	}
}

func TestTimelineRangeRejectsInvalidSpan(t *testing.T) {
	tenantID := int64(7)
	session := &cauth.Session{UserID: 10, TenantID: &tenantID}
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.Local)
	svc := &TimelineService{
		loadPerms: func(ctx context.Context, s *cauth.Session) (map[string]bool, error) {
			return map[string]bool{}, nil
		},
	}
	_, err := svc.Range(context.Background(), TimelineQueryDTO{
		StartDate: &api.Date{Time: start},
		EndDate:   &api.Date{Time: start.AddDate(2, 0, 0)},
	}, session)
	if err == nil {
		t.Fatal("expected error for span longer than one year")
	}
}
