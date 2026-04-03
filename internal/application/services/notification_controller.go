package services

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/gommon/log"

	"backend/internal/application/command"
	"backend/internal/domain/entities"
	"backend/internal/domain/repositories"
	"backend/internal/infra/logger"
	"backend/internal/infra/notifications"
)

type NotificationController struct {
	channelManager *notifications.ChannelManager
	rateLimiter    *RateLimiter
	deduplicator   *Deduplicator
	notifRepo      repositories.NotificationRepository
	logger         *logger.Logger
}

func NewNotificationControllerService(
	notifRepo repositories.NotificationRepository,
	channelManager *notifications.ChannelManager,
	logger *logger.Logger,
) *NotificationController {
	return &NotificationController{
		notifRepo:      notifRepo,
		channelManager: channelManager,
		rateLimiter:    NewRateLimiter(),
		deduplicator:   NewDeduplicator(),
		logger:         logger,
	}
}

func (s *NotificationController) sendToChannel(
	ctx context.Context,
	recipient entities.Recipient,
	rule *entities.NotificationRule,
	sendCommand *command.SendNotificationCommand,
) error {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	notif := &entities.Notification{
		ID:        uuid.New(),
		RuleID:    rule.ID,
		Event:     sendCommand.Event,
		Recipient: recipient,
		Subject:   s.buildSubject(sendCommand),
		Message:   s.buildMessage(sendCommand),
		Priority:  rule.Priority,
		Metadata:  sendCommand.Details,
	}

	provider, err := s.channelManager.GetProvider(recipient.Type)
	if err != nil {
		log.Errorf("Error getting provider for channel %s: %v", recipient.Type, err)
		return err
	}

	if err = provider.Send(ctx, notif); err != nil {
		log.Errorf("Error sending notification: %v", err)
		return err
	}
	return nil
}

func (s *NotificationController) SendNotification(sendNotificationCommand *command.SendNotificationCommand) error {
	enabled := true
	rules, err := s.notifRepo.GetRules(sendNotificationCommand.Ctx, &enabled, sendNotificationCommand.Event, sendNotificationCommand.ExperimentID, sendNotificationCommand.Severity, sendNotificationCommand.MetricID, sendNotificationCommand.Environment)
	if err != nil {
		log.Errorf("Failed to get active rules: %v", err)
		return err
	}
	var wg sync.WaitGroup
	for _, rule := range rules {
		if !s.rateLimiter.Allow(rule.ID, rule.RateLimit) {
			log.Warnf("Rate limit exceeded for rule %s", rule.ID)
			continue
		}

		dedupKey := s.generateDedupKey(rule.ID, sendNotificationCommand)
		if s.deduplicator.IsDuplicate(dedupKey) {
			log.Warnf("Duplicate notification blocked: %s", dedupKey)
			continue
		}

		for _, recipient := range rule.Recipients {
			wg.Add(1)
			go func(rec entities.Recipient, r *entities.NotificationRule) {
				defer wg.Done()
				err := s.sendToChannel(sendNotificationCommand.Ctx, rec, r, sendNotificationCommand)
				if err != nil {
					log.Errorf("Failed to send to recipient type %s, identifier %s: %v", rec.Type, rec.Identifier, err)
				}
			}(recipient, rule)
		}

		s.deduplicator.Mark(dedupKey, 5*time.Minute)
	}

	wg.Wait()
	return nil
}

func (s *NotificationController) buildSubject(sendCommand *command.SendNotificationCommand) string {
	return fmt.Sprintf("[%s] %s - %s", sendCommand.Severity, sendCommand.Event, sendCommand.ExperimentName)
}

func (s *NotificationController) buildMessage(sendCommand *command.SendNotificationCommand) string {
	msg := sendCommand.Message

	if sendCommand.ExperimentName != "" {
		msg += fmt.Sprintf("\n\nExperiment: %s", sendCommand.ExperimentName)
	}

	msg += fmt.Sprintf("\n\nTime: %s", sendCommand.Timestamp.Format(time.RFC3339))

	return msg
}

func (s *NotificationController) generateDedupKey(ruleID uuid.UUID, sendCommand *command.SendNotificationCommand) string {
	return fmt.Sprintf("%s:%s:%s", ruleID, sendCommand.Event, sendCommand.ExperimentID.String())
}

type RateLimiter struct {
	counters map[uuid.UUID]*RateCounter
	mu       sync.RWMutex
}

type RateCounter struct {
	Count       int
	WindowStart time.Time
}

func NewRateLimiter() *RateLimiter {
	return &RateLimiter{
		counters: make(map[uuid.UUID]*RateCounter),
	}
}

func (rl *RateLimiter) Allow(ruleID uuid.UUID, limit *entities.RateLimit) bool {
	if limit == nil {
		return true
	}

	rl.mu.Lock()
	defer rl.mu.Unlock()

	counter, exists := rl.counters[ruleID]
	now := time.Now()

	if !exists || now.Sub(counter.WindowStart) > time.Duration(limit.WindowSeconds)*time.Second {
		// NewBotConnection window
		rl.counters[ruleID] = &RateCounter{
			Count:       1,
			WindowStart: now,
		}
		return true
	}

	if counter.Count >= limit.MaxNotifications {
		return false
	}

	counter.Count++
	return true
}

type Deduplicator struct {
	cache map[string]time.Time
	mu    sync.RWMutex
}

func NewDeduplicator() *Deduplicator {
	d := &Deduplicator{
		cache: make(map[string]time.Time),
	}

	// Cleanup expired entries every minute
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		for range ticker.C {
			d.cleanup()
		}
	}()

	return d
}

func (d *Deduplicator) IsDuplicate(key string) bool {
	d.mu.RLock()
	defer d.mu.RUnlock()

	expiry, exists := d.cache[key]
	if !exists {
		return false
	}

	return time.Now().Before(expiry)
}

func (d *Deduplicator) Mark(key string, ttl time.Duration) {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.cache[key] = time.Now().Add(ttl)
}

func (d *Deduplicator) cleanup() {
	d.mu.Lock()
	defer d.mu.Unlock()

	now := time.Now()
	for key, expiry := range d.cache {
		if now.After(expiry) {
			delete(d.cache, key)
		}
	}
}
