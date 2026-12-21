package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/projectsphere/backend/ent"
)

// notificationListIntegrationResponse represents the notification list API response.
type notificationListIntegrationResponse struct {
	Notifications []json.RawMessage `json:"notifications"`
	Total         int               `json:"total"`
	Page          int               `json:"page"`
	PageSize      int               `json:"page_size"`
}

// createSecurityTestNotification creates a notification for integration testing.
func createSecurityTestNotification(
	t *testing.T,
	env *securityTestEnv,
	tenantID uuid.UUID,
	userID uuid.UUID,
	title string,
	isRead bool,
) *ent.Notification {
	t.Helper()

	notification, err := env.client.Notification.Create().
		SetTenantID(tenantID).
		SetUserID(userID).
		SetTitle(title).
		SetMessage("Integration test notification").
		SetIsRead(isRead).
		Save(context.Background())

	if err != nil {
		t.Fatalf("create notification %q: %v", title, err)
	}

	return notification
}

// decodeNotificationList decodes a notification list response.
func decodeNotificationList(
	t *testing.T,
	body []byte,
) notificationListIntegrationResponse {
	t.Helper()

	var result notificationListIntegrationResponse

	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatalf("decode notification list: %v", err)
	}

	return result
}

// getNotificationReadState retrieves the current read status from the database.
func getNotificationReadState(
	t *testing.T,
	env *securityTestEnv,
	notificationID uuid.UUID,
) bool {
	t.Helper()

	result, err := env.client.Notification.Get(
		context.Background(),
		notificationID,
	)
	if err != nil {
		t.Fatalf("get notification %s: %v", notificationID, err)
	}

	return result.IsRead
}

// TestNotificationAPIIntegration verifies notification listing,
// filtering, unread counts, read operations, and ownership isolation.
func TestNotificationAPIIntegration(t *testing.T) {
	env := newSecurityTestEnv(t)

	// Create three notifications for Team Member A.
	memberUnreadOne := createSecurityTestNotification(
		t,
		env,
		env.tenantA.ID,
		env.memberA.ID,
		"Member notification one",
		false,
	)

	memberUnreadTwo := createSecurityTestNotification(
		t,
		env,
		env.tenantA.ID,
		env.memberA.ID,
		"Member notification two",
		false,
	)

	memberRead := createSecurityTestNotification(
		t,
		env,
		env.tenantA.ID,
		env.memberA.ID,
		"Member notification already read",
		true,
	)

	// Create a notification for another user in Tenant A.
	adminANotification := createSecurityTestNotification(
		t,
		env,
		env.tenantA.ID,
		env.adminA.ID,
		"Admin A private notification",
		false,
	)

	// Create a notification belonging to another tenant.
	adminBNotification := createSecurityTestNotification(
		t,
		env,
		env.tenantB.ID,
		env.adminB.ID,
		"Admin B private notification",
		false,
	)

	memberToken := tokenForUser(
		t,
		env.memberA,
		env.tenantA.ID.String(),
	)

	// --------------------------------------------------
	// 1. List notifications with pagination.
	// --------------------------------------------------

	firstPageResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodGet,
		"/api/v1/notifications?page=1&page_size=2",
		memberToken,
		"",
		nil,
	)

	if firstPageResponse.Code != http.StatusOK {
		t.Fatalf(
			"list first page: expected 200, got %d: %s",
			firstPageResponse.Code,
			firstPageResponse.Body.String(),
		)
	}

	firstPage := decodeNotificationList(
		t,
		firstPageResponse.Body.Bytes(),
	)

	if firstPage.Total != 3 ||
		firstPage.Page != 1 ||
		firstPage.PageSize != 2 ||
		len(firstPage.Notifications) != 2 {

		t.Fatalf(
			"unexpected first page: total=%d page=%d page_size=%d records=%d",
			firstPage.Total,
			firstPage.Page,
			firstPage.PageSize,
			len(firstPage.Notifications),
		)
	}

	// Request the second page.
	secondPageResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodGet,
		"/api/v1/notifications?page=2&page_size=2",
		memberToken,
		"",
		nil,
	)

	if secondPageResponse.Code != http.StatusOK {
		t.Fatalf(
			"list second page: expected 200, got %d: %s",
			secondPageResponse.Code,
			secondPageResponse.Body.String(),
		)
	}

	secondPage := decodeNotificationList(
		t,
		secondPageResponse.Body.Bytes(),
	)

	if secondPage.Total != 3 ||
		secondPage.Page != 2 ||
		len(secondPage.Notifications) != 1 {

		t.Fatalf(
			"unexpected second page: total=%d page=%d records=%d",
			secondPage.Total,
			secondPage.Page,
			len(secondPage.Notifications),
		)
	}

	// --------------------------------------------------
	// 2. Verify unread notification filtering.
	// --------------------------------------------------

	unreadResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodGet,
		"/api/v1/notifications?is_read=false",
		memberToken,
		"",
		nil,
	)

	if unreadResponse.Code != http.StatusOK {
		t.Fatalf(
			"list unread notifications: expected 200, got %d: %s",
			unreadResponse.Code,
			unreadResponse.Body.String(),
		)
	}

	unreadList := decodeNotificationList(
		t,
		unreadResponse.Body.Bytes(),
	)

	if unreadList.Total != 2 ||
		len(unreadList.Notifications) != 2 {

		t.Fatalf(
			"expected 2 unread notifications, got total=%d records=%d",
			unreadList.Total,
			len(unreadList.Notifications),
		)
	}

	// --------------------------------------------------
	// 3. Verify read notification filtering.
	// --------------------------------------------------

	readResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodGet,
		"/api/v1/notifications?is_read=true",
		memberToken,
		"",
		nil,
	)

	if readResponse.Code != http.StatusOK {
		t.Fatalf(
			"list read notifications: expected 200, got %d: %s",
			readResponse.Code,
			readResponse.Body.String(),
		)
	}

	readList := decodeNotificationList(
		t,
		readResponse.Body.Bytes(),
	)

	if readList.Total != 1 ||
		len(readList.Notifications) != 1 {

		t.Fatalf(
			"expected 1 read notification, got total=%d records=%d",
			readList.Total,
			len(readList.Notifications),
		)
	}

	// --------------------------------------------------
	// 4. Verify invalid filters are rejected.
	// --------------------------------------------------

	invalidFilterResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodGet,
		"/api/v1/notifications?is_read=invalid",
		memberToken,
		"",
		nil,
	)

	if invalidFilterResponse.Code != http.StatusBadRequest {
		t.Fatalf(
			"invalid is_read filter: expected 400, got %d",
			invalidFilterResponse.Code,
		)
	}

	invalidPageSizeResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodGet,
		"/api/v1/notifications?page_size=101",
		memberToken,
		"",
		nil,
	)

	if invalidPageSizeResponse.Code != http.StatusBadRequest {
		t.Fatalf(
			"invalid page size: expected 400, got %d",
			invalidPageSizeResponse.Code,
		)
	}

	// --------------------------------------------------
	// 5. Verify unread notification count.
	// --------------------------------------------------

	countResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodGet,
		"/api/v1/notifications/unread-count",
		memberToken,
		"",
		nil,
	)

	if countResponse.Code != http.StatusOK {
		t.Fatalf(
			"unread count: expected 200, got %d: %s",
			countResponse.Code,
			countResponse.Body.String(),
		)
	}

	var countResult struct {
		UnreadCount int `json:"unread_count"`
	}

	if err := json.Unmarshal(
		countResponse.Body.Bytes(),
		&countResult,
	); err != nil {
		t.Fatalf("decode unread count: %v", err)
	}

	if countResult.UnreadCount != 2 {
		t.Fatalf(
			"expected unread count 2, got %d",
			countResult.UnreadCount,
		)
	}

	// --------------------------------------------------
	// 6. Mark one notification as read.
	// --------------------------------------------------

	markReadResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodPatch,
		"/api/v1/notifications/"+memberUnreadOne.ID.String()+"/read",
		memberToken,
		"",
		nil,
	)

	if markReadResponse.Code != http.StatusOK {
		t.Fatalf(
			"mark notification read: expected 200, got %d: %s",
			markReadResponse.Code,
			markReadResponse.Body.String(),
		)
	}

	if !getNotificationReadState(t, env, memberUnreadOne.ID) {
		t.Fatal("notification was not marked as read in the database")
	}

	// --------------------------------------------------
	// 7. Prevent access to another user's notification.
	// --------------------------------------------------

	otherUserMarkResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodPatch,
		"/api/v1/notifications/"+adminANotification.ID.String()+"/read",
		memberToken,
		"",
		nil,
	)

	if otherUserMarkResponse.Code != http.StatusNotFound {
		t.Fatalf(
			"mark another user's notification: expected 404, got %d: %s",
			otherUserMarkResponse.Code,
			otherUserMarkResponse.Body.String(),
		)
	}

	if getNotificationReadState(t, env, adminANotification.ID) {
		t.Fatal("another user's notification was modified")
	}

	// --------------------------------------------------
	// 8. Prevent access to another tenant's notification.
	// --------------------------------------------------

	otherTenantMarkResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodPatch,
		"/api/v1/notifications/"+adminBNotification.ID.String()+"/read",
		memberToken,
		"",
		nil,
	)

	if otherTenantMarkResponse.Code != http.StatusNotFound {
		t.Fatalf(
			"mark another tenant's notification: expected 404, got %d: %s",
			otherTenantMarkResponse.Code,
			otherTenantMarkResponse.Body.String(),
		)
	}

	if getNotificationReadState(t, env, adminBNotification.ID) {
		t.Fatal("another tenant's notification was modified")
	}

	// --------------------------------------------------
	// 9. Mark all remaining notifications as read.
	// --------------------------------------------------

	markAllResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodPatch,
		"/api/v1/notifications/read-all",
		memberToken,
		"",
		nil,
	)

	if markAllResponse.Code != http.StatusOK {
		t.Fatalf(
			"mark all notifications read: expected 200, got %d: %s",
			markAllResponse.Code,
			markAllResponse.Body.String(),
		)
	}

	var markAllResult struct {
		UpdatedCount int `json:"updated_count"`
	}

	if err := json.Unmarshal(
		markAllResponse.Body.Bytes(),
		&markAllResult,
	); err != nil {
		t.Fatalf("decode mark all response: %v", err)
	}

	if markAllResult.UpdatedCount != 1 {
		t.Fatalf(
			"expected 1 remaining notification to be updated, got %d",
			markAllResult.UpdatedCount,
		)
	}

	// --------------------------------------------------
	// 10. Verify unread count is now zero.
	// --------------------------------------------------

	finalCountResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodGet,
		"/api/v1/notifications/unread-count",
		memberToken,
		"",
		nil,
	)

	if finalCountResponse.Code != http.StatusOK {
		t.Fatalf(
			"final unread count: expected 200, got %d",
			finalCountResponse.Code,
		)
	}

	if err := json.Unmarshal(
		finalCountResponse.Body.Bytes(),
		&countResult,
	); err != nil {
		t.Fatalf("decode final unread count: %v", err)
	}

	if countResult.UnreadCount != 0 {
		t.Fatalf(
			"expected final unread count 0, got %d",
			countResult.UnreadCount,
		)
	}

	if !getNotificationReadState(t, env, memberUnreadTwo.ID) {
		t.Fatal("mark all read did not update the remaining member notification")
	}

	// --------------------------------------------------
	// 11. Verify other users' notifications are unchanged.
	// --------------------------------------------------

	if getNotificationReadState(t, env, adminANotification.ID) {
		t.Fatal("mark-all-read modified another user's notification")
	}

	if getNotificationReadState(t, env, adminBNotification.ID) {
		t.Fatal("mark-all-read modified another tenant's notification")
	}

	if !getNotificationReadState(t, env, memberRead.ID) {
		t.Fatal("existing read notification unexpectedly became unread")
	}

	// --------------------------------------------------
	// 12. Verify repeated mark-all-read is safe.
	// --------------------------------------------------

	repeatedMarkAllResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodPatch,
		"/api/v1/notifications/read-all",
		memberToken,
		"",
		nil,
	)

	if repeatedMarkAllResponse.Code != http.StatusOK {
		t.Fatalf(
			"repeat mark-all-read: expected 200, got %d",
			repeatedMarkAllResponse.Code,
		)
	}

	var repeatedResult struct {
		UpdatedCount int `json:"updated_count"`
	}

	if err := json.Unmarshal(
		repeatedMarkAllResponse.Body.Bytes(),
		&repeatedResult,
	); err != nil {
		t.Fatalf("decode repeated mark-all response: %v", err)
	}

	if repeatedResult.UpdatedCount != 0 {
		t.Fatalf(
			"expected repeated mark-all to update 0 records, got %d",
			repeatedResult.UpdatedCount,
		)
	}

	// --------------------------------------------------
	// 13. Reject an invalid notification UUID.
	// --------------------------------------------------

	invalidIDResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodPatch,
		"/api/v1/notifications/not-a-uuid/read",
		memberToken,
		"",
		nil,
	)

	if invalidIDResponse.Code != http.StatusBadRequest {
		t.Fatalf(
			"invalid notification ID: expected 400, got %d",
			invalidIDResponse.Code,
		)
	}
}
