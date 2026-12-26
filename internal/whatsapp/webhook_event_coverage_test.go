package whatsapp

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	hlog "github.com/arandu-io/hesape/log"
	"go.mau.fi/whatsmeow/types/events"

	dbtypes "github.com/hyz-is/arandu-whatsapp/internal/database/types"
)

const auditedWhatsmeowVersion = "v0.0.0-20261222190848-64f7de68a738"

func TestWhatsmeowVersionForWebhookCoverage(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "go.mod"))
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}
	want := "go.mau.fi/whatsmeow " + auditedWhatsmeowVersion
	if !strings.Contains(string(data), want) {
		t.Fatalf("whatsmeow version changed from audited %s; refresh webhook coverage matrix", auditedWhatsmeowVersion)
	}
}

type eventCoverageStatus string

const (
	coverageCovered               eventCoverageStatus = "covered"
	coverageHandledWithoutWebhook eventCoverageStatus = "handled_without_webhook"
	coverageIntentionallyIgnored  eventCoverageStatus = "intentionally_ignored"
	coverageDuplicate             eventCoverageStatus = "duplicate"
	coverageInternalOnly          eventCoverageStatus = "internal_only"
	coverageUnsupported           eventCoverageStatus = "unsupported"
)

type eventCoverageEntry struct {
	Name          string
	Handler       string
	WebhookEvent  dbtypes.WebhookEvent
	Status        eventCoverageStatus
	Justification string
}

func TestWebhookEventCoverage(t *testing.T) {
	known := knownWhatsmeowEventTypes()
	if len(known) != 80 {
		t.Fatalf("unexpected whatsmeow event type count: %d", len(known))
	}
	seen := map[string]struct{}{}
	for _, name := range known {
		if _, ok := seen[name]; ok {
			t.Fatalf("duplicate known event type %s", name)
		}
		seen[name] = struct{}{}
	}

	coverage := webhookCoverageMatrix()
	if len(coverage) != len(known) {
		t.Fatalf("coverage matrix count mismatch: known=%d matrix=%d", len(known), len(coverage))
	}
	for _, entry := range coverage {
		if _, ok := seen[entry.Name]; !ok {
			t.Fatalf("coverage entry %s is not in known whatsmeow events", entry.Name)
		}
		if entry.Handler == "" {
			t.Fatalf("coverage entry %s has no handler classification", entry.Name)
		}
		switch entry.Status {
		case coverageCovered:
			if entry.WebhookEvent == "" || !entry.WebhookEvent.IsSupported() {
				t.Fatalf("covered event %s has unsupported webhook %s", entry.Name, entry.WebhookEvent)
			}
		case coverageHandledWithoutWebhook, coverageIntentionallyIgnored, coverageDuplicate, coverageInternalOnly, coverageUnsupported:
			if strings.TrimSpace(entry.Justification) == "" {
				t.Fatalf("%s event %s must have justification", entry.Status, entry.Name)
			}
		default:
			t.Fatalf("event %s has invalid status %s", entry.Name, entry.Status)
		}
	}
}

func TestUnhandledWhatsAppEventLogsSafeMetadata(t *testing.T) {
	logger, records := hlog.Capture()
	service := &Service{logger: logger}
	ctx := hlog.Into(context.Background(), logger)
	service.logUnhandledWhatsAppEvent(ctx, &ManagedWhatsAppClient{InstanceID: "42", InstanceName: "beplus"}, &events.PairPasskeyRequest{})

	if records.Len() != 1 {
		t.Fatalf("captured %d records, want 1", records.Len())
	}
	line := records.All()[0]
	if line.Message != "unhandled whatsapp event" ||
		line.Attrs["event_type"] != "*events.PairPasskeyRequest" ||
		line.Attrs["package"] != "go.mau.fi/whatsmeow/types/events" ||
		line.Attrs["instance_id"] != "42" ||
		line.Attrs["instance_name"] != "beplus" {
		t.Fatalf("unexpected log record: %#v", line)
	}
}

func knownWhatsmeowEventTypes() []string {
	return []string{
		"AppState",
		"AppStateSyncComplete",
		"AppStateSyncError",
		"Archive",
		"Blocklist",
		"BlocklistChange",
		"BusinessName",
		"CallAccept",
		"CallOffer",
		"CallOfferNotice",
		"CallPreAccept",
		"CallReject",
		"CallRelayLatency",
		"CallTerminate",
		"CallTransport",
		"CATRefreshError",
		"ChatPresence",
		"ClearChat",
		"ClientOutdated",
		"Connected",
		"ConnectFailure",
		"Contact",
		"DeleteChat",
		"DeleteForMe",
		"Disconnected",
		"FBCallEvent",
		"FBMessage",
		"GroupInfo",
		"HistorySync",
		"IdentityChange",
		"JoinedGroup",
		"KeepAliveRestored",
		"KeepAliveTimeout",
		"LabelAssociationChat",
		"LabelAssociationMessage",
		"LabelEdit",
		"LoggedOut",
		"ManualLoginReconnect",
		"MarkChatAsRead",
		"MediaRetry",
		"MediaRetryError",
		"Message",
		"MexNotificationData",
		"Mute",
		"NewsletterJoin",
		"NewsletterLeave",
		"NewsletterLiveUpdate",
		"NewsletterMessageMeta",
		"NewsletterMilestone",
		"NewsletterMuteChange",
		"NotifyAccountReachoutTimelock",
		"OfflineSyncCompleted",
		"OfflineSyncPreview",
		"PairCodeRefresh",
		"PairError",
		"PairPasskeyConfirmation",
		"PairPasskeyError",
		"PairPasskeyRequest",
		"PairSuccess",
		"Picture",
		"Pin",
		"Presence",
		"PrivacySettings",
		"PushName",
		"PushNameSetting",
		"QR",
		"QRScannedWithoutMultidevice",
		"Receipt",
		"RotateADVSecret",
		"ScheduledMessagePost",
		"ScheduledMessageReveal",
		"Star",
		"StreamError",
		"StreamReplaced",
		"TemporaryBan",
		"UnarchiveChatsSetting",
		"UndecryptableMessage",
		"UnknownCallEvent",
		"UserAbout",
		"UserStatusMute",
	}
}

func webhookCoverageMatrix() []eventCoverageEntry {
	return []eventCoverageEntry{
		{"AppState", "registerEventHandlers", dbtypes.WebhookEventStatusInstance, coverageCovered, ""},
		{"AppStateSyncComplete", "registerEventHandlers", dbtypes.WebhookEventStatusInstance, coverageCovered, ""},
		{"AppStateSyncError", "registerEventHandlers", dbtypes.WebhookEventStatusInstance, coverageCovered, ""},
		{"Archive", "registerEventHandlers", dbtypes.WebhookEventChatsUpdated, coverageCovered, ""},
		{"Blocklist", "registerEventHandlers", dbtypes.WebhookEventChatsUpdated, coverageCovered, ""},
		{"BlocklistChange", "registerEventHandlers", dbtypes.WebhookEventChatsUpdated, coverageCovered, ""},
		{"BusinessName", "EventPersistenceService.HandleBusinessName", dbtypes.WebhookEventContactsUpdated, coverageCovered, ""},
		{"CallAccept", "registerEventHandlers", dbtypes.WebhookEventCallUpsert, coverageCovered, ""},
		{"CallOffer", "registerEventHandlers", dbtypes.WebhookEventCallUpsert, coverageCovered, ""},
		{"CallOfferNotice", "registerEventHandlers", dbtypes.WebhookEventCallUpsert, coverageCovered, ""},
		{"CallPreAccept", "registerEventHandlers", dbtypes.WebhookEventCallUpsert, coverageCovered, ""},
		{"CallReject", "registerEventHandlers", dbtypes.WebhookEventCallUpsert, coverageCovered, ""},
		{"CallRelayLatency", "registerEventHandlers", dbtypes.WebhookEventCallUpsert, coverageCovered, ""},
		{"CallTerminate", "registerEventHandlers", dbtypes.WebhookEventCallUpsert, coverageCovered, ""},
		{"CallTransport", "registerEventHandlers", dbtypes.WebhookEventCallUpsert, coverageCovered, ""},
		{"CATRefreshError", "registerEventHandlers", dbtypes.WebhookEventConnectionUpdated, coverageCovered, ""},
		{"ChatPresence", "registerEventHandlers", dbtypes.WebhookEventPresenceUpdated, coverageCovered, ""},
		{"ClearChat", "registerEventHandlers", dbtypes.WebhookEventChatsUpdated, coverageCovered, ""},
		{"ClientOutdated", "registerEventHandlers", dbtypes.WebhookEventStatusInstance, coverageCovered, ""},
		{"Connected", "registerEventHandlers", dbtypes.WebhookEventConnectionUpdated, coverageCovered, ""},
		{"ConnectFailure", "registerEventHandlers", dbtypes.WebhookEventConnectionUpdated, coverageCovered, ""},
		{"Contact", "EventPersistenceService.HandleContact", dbtypes.WebhookEventContactsUpsert, coverageCovered, ""},
		{"DeleteChat", "registerEventHandlers", dbtypes.WebhookEventChatsDeleted, coverageCovered, ""},
		{"DeleteForMe", "registerEventHandlers", dbtypes.WebhookEventMessagesDeleted, coverageCovered, ""},
		{"Disconnected", "registerEventHandlers", dbtypes.WebhookEventConnectionUpdated, coverageCovered, ""},
		{"FBMessage", "EventPersistenceService.HandleFBMessage", dbtypes.WebhookEventMessagesUpsert, coverageDuplicate, "same normalized contract as Message, emitted once through persistence for FB messages"},
		{"GroupInfo", "registerEventHandlers", dbtypes.WebhookEventGroupsUpdated, coverageCovered, ""},
		{"HistorySync", "registerEventHandlers", dbtypes.WebhookEventHistorySync, coverageCovered, ""},
		{"IdentityChange", "registerEventHandlers", dbtypes.WebhookEventIdentityUpdated, coverageCovered, ""},
		{"JoinedGroup", "registerEventHandlers", dbtypes.WebhookEventGroupsUpsert, coverageCovered, ""},
		{"KeepAliveRestored", "registerEventHandlers", dbtypes.WebhookEventConnectionUpdated, coverageCovered, ""},
		{"KeepAliveTimeout", "registerEventHandlers", dbtypes.WebhookEventConnectionUpdated, coverageCovered, ""},
		{"LabelAssociationChat", "registerEventHandlers", dbtypes.WebhookEventLabelsAssociation, coverageCovered, ""},
		{"LabelAssociationMessage", "registerEventHandlers", dbtypes.WebhookEventLabelsAssociation, coverageCovered, ""},
		{"LabelEdit", "registerEventHandlers", dbtypes.WebhookEventLabelsEdit, coverageCovered, ""},
		{"LoggedOut", "registerEventHandlers", dbtypes.WebhookEventConnectionUpdated, coverageCovered, ""},
		{"ManualLoginReconnect", "registerEventHandlers", dbtypes.WebhookEventConnectionUpdated, coverageCovered, ""},
		{"MarkChatAsRead", "registerEventHandlers", dbtypes.WebhookEventChatsUpdated, coverageCovered, ""},
		{"MediaRetry", "registerEventHandlers", dbtypes.WebhookEventMediaRetry, coverageCovered, ""},
		{"MediaRetryError", "MediaRetry payload member", "", coverageInternalOnly, "support struct nested in MediaRetry, not emitted independently by AddEventHandler"},
		{"Message", "EventPersistenceService.HandleMessage", dbtypes.WebhookEventMessagesUpsert, coverageCovered, ""},
		{"MexNotificationData", "newsletter payload member", "", coverageInternalOnly, "support struct embedded in newsletter events, not emitted independently by AddEventHandler"},
		{"Mute", "registerEventHandlers", dbtypes.WebhookEventChatsUpdated, coverageCovered, ""},
		{"NewsletterJoin", "registerEventHandlers", dbtypes.WebhookEventNewsletter, coverageCovered, ""},
		{"NewsletterLeave", "registerEventHandlers", dbtypes.WebhookEventNewsletter, coverageCovered, ""},
		{"NewsletterLiveUpdate", "registerEventHandlers", dbtypes.WebhookEventNewsletter, coverageCovered, ""},
		{"NewsletterMessageMeta", "Message.NewsletterMeta", "", coverageInternalOnly, "metadata struct attached to Message, not emitted independently"},
		{"NewsletterMuteChange", "registerEventHandlers", dbtypes.WebhookEventNewsletter, coverageCovered, ""},
		{"NotifyAccountReachoutTimelock", "registerEventHandlers", dbtypes.WebhookEventStatusInstance, coverageCovered, ""},
		{"OfflineSyncCompleted", "registerEventHandlers", dbtypes.WebhookEventStatusInstance, coverageCovered, ""},
		{"OfflineSyncPreview", "registerEventHandlers", dbtypes.WebhookEventStatusInstance, coverageCovered, ""},
		{"PairError", "registerEventHandlers", dbtypes.WebhookEventConnectionUpdated, coverageCovered, ""},
		{"PairPasskeyConfirmation", "fallback log", "", coverageIntentionallyIgnored, "passkey confirmation code is interactive pairing data and is not sent as webhook"},
		{"PairPasskeyError", "fallback log", "", coverageHandledWithoutWebhook, "safe fallback logs the concrete type; passkey pairing is not part of stable webhook contract"},
		{"PairPasskeyRequest", "fallback log", "", coverageIntentionallyIgnored, "contains passkey public-key challenge details and should not be serialized to webhook"},
		{"PairSuccess", "registerEventHandlers", dbtypes.WebhookEventConnectionUpdated, coverageCovered, ""},
		{"Picture", "registerEventHandlers", dbtypes.WebhookEventProfilePictureUpdated, coverageCovered, ""},
		{"Pin", "registerEventHandlers", dbtypes.WebhookEventChatsUpdated, coverageCovered, ""},
		{"Presence", "registerEventHandlers", dbtypes.WebhookEventPresenceUpdated, coverageCovered, ""},
		{"PrivacySettings", "registerEventHandlers", dbtypes.WebhookEventStatusInstance, coverageCovered, ""},
		{"PushName", "EventPersistenceService.HandlePushName", dbtypes.WebhookEventContactsUpdated, coverageCovered, ""},
		{"PushNameSetting", "registerEventHandlers", dbtypes.WebhookEventSettingsUpdated, coverageCovered, ""},
		{"QR", "QR channel", dbtypes.WebhookEventQRCodeUpdated, coverageCovered, ""},
		{"QRScannedWithoutMultidevice", "QR channel/fallback log", "", coverageHandledWithoutWebhook, "QR channel maps this to pairing failure state; AddEventHandler fallback logs future direct emissions safely"},
		{"Receipt", "EventPersistenceService.HandleReceipt", dbtypes.WebhookEventMessagesUpdated, coverageCovered, ""},
		{"Star", "registerEventHandlers", dbtypes.WebhookEventMessagesStarred, coverageCovered, ""},
		{"StreamError", "registerEventHandlers", dbtypes.WebhookEventConnectionUpdated, coverageCovered, ""},
		{"StreamReplaced", "registerEventHandlers", dbtypes.WebhookEventConnectionUpdated, coverageCovered, ""},
		{"TemporaryBan", "registerEventHandlers", dbtypes.WebhookEventStatusInstance, coverageCovered, ""},
		{"UnarchiveChatsSetting", "registerEventHandlers", dbtypes.WebhookEventChatsUpdated, coverageCovered, ""},
		{"UndecryptableMessage", "registerEventHandlers", dbtypes.WebhookEventMessagesUndecryptable, coverageCovered, ""},
		{"UnknownCallEvent", "registerEventHandlers", dbtypes.WebhookEventCallUpsert, coverageCovered, ""},
		{"UserAbout", "registerEventHandlers", dbtypes.WebhookEventUserAboutUpdated, coverageCovered, ""},
		{"UserStatusMute", "registerEventHandlers", dbtypes.WebhookEventSettingsUpdated, coverageCovered, ""},
		{"FBCallEvent", "fallback log", "", coverageHandledWithoutWebhook, "call events of Facebook-bridged chats; the call webhook covers WhatsApp calls, and the safe fallback logs the concrete type"},
		{"NewsletterMilestone", "fallback log", "", coverageHandledWithoutWebhook, "a newsletter's milestone notice is not part of the newsletter webhook contract; the safe fallback logs the concrete type"},
		{"PairCodeRefresh", "fallback log", "", coverageIntentionallyIgnored, "a refreshed phone-number pairing code is interactive pairing data and is not sent as webhook"},
		{"RotateADVSecret", "fallback log", "", coverageIntentionallyIgnored, "device secret rotation is handled inside whatsmeow and carries key material that is never serialized"},
		{"ScheduledMessagePost", "fallback log", "", coverageHandledWithoutWebhook, "scheduled group messages have no webhook event yet; the safe fallback logs the concrete type"},
		{"ScheduledMessageReveal", "fallback log", "", coverageHandledWithoutWebhook, "scheduled group messages have no webhook event yet; the safe fallback logs the concrete type"},
	}
}
