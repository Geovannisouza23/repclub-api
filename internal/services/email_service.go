package services

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"html/template"
	"log"
	"strings"
	texttemplate "text/template"
	"time"

	"repclub-api/config"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"
)

var ErrEmailNotConfigured = errors.New("email service is not configured")

type EmailService interface {
	Available() bool
	SendEmail(ctx context.Context, input EmailMessage) error
	SendPaymentConfirmation(ctx context.Context, userEmail string, data PaymentConfirmationEmailData) error
	SendBookingConfirmation(ctx context.Context, userEmail string, data BookingConfirmationEmailData) error
	SendPasswordReset(ctx context.Context, userEmail string, data PasswordResetEmailData) error
	SendAdminPasswordChangeNotification(ctx context.Context, userEmail string, data AdminPasswordChangeEmailData) error
	SendContactFormMessage(ctx context.Context, data ContactFormEmailData) error
}

type EmailProvider interface {
	SendEmail(ctx context.Context, input EmailMessage) error
}

type EmailMessage struct {
	From     string
	To       []string
	ReplyTo  []string
	Subject  string
	HTMLBody string
	TextBody string
}

type PaymentConfirmationEmailData struct {
	UserName         string
	PlanName         string
	Amount           string
	Date             string
	Time             string
	MembershipEndsAt string
	PaymentID        string
}

type BookingConfirmationEmailData struct {
	UserName       string
	Date           string
	Time           string
	Trainer        string
	BookingDetails string
	BookingID      string
}

type PasswordResetEmailData struct {
	UserName          string
	TemporaryPassword string
	Date              string
	Time              string
}

type AdminPasswordChangeEmailData struct {
	UserName          string
	TemporaryPassword string
	Date              string
	Time              string
}

type ContactFormEmailData struct {
	UserName  string
	UserEmail string
	Subject   string
	Message   string
	Date      string
	Time      string
}

type emailService struct {
	provider EmailProvider
	from     string
	contactTo string
	logger   *log.Logger
}

type sesEmailProvider struct {
	client *sesv2.Client
}

type noopEmailProvider struct {
	reason error
}

func NewEmailService(ctx context.Context, cfg *config.Config, logger *log.Logger) EmailService {
	provider, err := newSESEmailProvider(ctx, cfg)
	if err != nil {
		logger.Printf("email provider unavailable: %v", err)
		provider = &noopEmailProvider{reason: err}
	}

	contactTo := strings.TrimSpace(cfg.ContactEmailTo)
	if contactTo == "" {
		contactTo = strings.TrimSpace(cfg.EmailFrom)
	}
	if logger != nil {
		logger.Printf("email provider ready: from=%q contact_to=%q provider=%T", cfg.EmailFrom, contactTo, provider)
	}
	return &emailService{
		provider: provider,
		from:     cfg.EmailFrom,
		contactTo: contactTo,
		logger:   logger,
	}
}

func (s *emailService) SendEmail(ctx context.Context, input EmailMessage) error {
	if s == nil || s.provider == nil {
		if s != nil && s.logger != nil {
			s.logger.Printf("email not configured: nil provider")
		}
		return ErrEmailNotConfigured
	}
	if input.From == "" {
		input.From = s.from
	}
	if input.From == "" || len(input.To) == 0 {
		if s.logger != nil {
			s.logger.Printf("email not configured: from=%q to=%v", input.From, input.To)
		}
		return ErrEmailNotConfigured
	}

	if s.logger != nil {
		s.logger.Printf("sending email: from=%s to=%v subject=%q reply_to=%v", input.From, input.To, input.Subject, input.ReplyTo)
	}
	err := s.provider.SendEmail(ctx, input)
	if err != nil && s.logger != nil {
		s.logger.Printf("email send failed: %v", err)
	}
	return err
}

func (s *emailService) Available() bool {
	if s == nil || s.provider == nil || s.from == "" {
		return false
	}
	_, isNoop := s.provider.(*noopEmailProvider)
	return !isNoop
}

func (s *emailService) SendPaymentConfirmation(ctx context.Context, userEmail string, data PaymentConfirmationEmailData) error {
	return s.sendTemplateEmail(ctx, emailTemplatePaymentConfirmation, []string{userEmail}, nil, data)
}

func (s *emailService) SendBookingConfirmation(ctx context.Context, userEmail string, data BookingConfirmationEmailData) error {
	return s.sendTemplateEmail(ctx, emailTemplateBookingConfirmation, []string{userEmail}, nil, data)
}

func (s *emailService) SendPasswordReset(ctx context.Context, userEmail string, data PasswordResetEmailData) error {
	return s.sendTemplateEmail(ctx, emailTemplatePasswordReset, []string{userEmail}, nil, data)
}

func (s *emailService) SendAdminPasswordChangeNotification(ctx context.Context, userEmail string, data AdminPasswordChangeEmailData) error {
	return s.sendTemplateEmail(ctx, emailTemplateAdminPasswordChangeNotice, []string{userEmail}, nil, data)
}

func (s *emailService) SendContactFormMessage(ctx context.Context, data ContactFormEmailData) error {
	to := s.contactTo
	if strings.TrimSpace(to) == "" {
		to = s.from
	}
	return s.sendTemplateEmail(ctx, emailTemplateContactFormMessage, []string{to}, []string{data.UserEmail}, data)
}

func (s *emailService) sendTemplateEmail(ctx context.Context, templateName string, to []string, replyTo []string, data any) error {
	set, ok := emailTemplates[templateName]
	if !ok {
		return fmt.Errorf("email template not found: %s", templateName)
	}

	subject, err := renderTextTemplate(set.Subject, data)
	if err != nil {
		if s.logger != nil {
			s.logger.Printf("email subject render failed: %v", err)
		}
		return err
	}
	htmlBody, err := renderHTMLTemplate(set.HTML, data)
	if err != nil {
		if s.logger != nil {
			s.logger.Printf("email html render failed: %v", err)
		}
		return err
	}
	textBody, err := renderTextTemplate(set.Text, data)
	if err != nil {
		if s.logger != nil {
			s.logger.Printf("email text render failed: %v", err)
		}
		return err
	}

	return s.SendEmail(ctx, EmailMessage{
		To:       to,
		ReplyTo:  replyTo,
		Subject:  subject,
		HTMLBody: htmlBody,
		TextBody: textBody,
	})
}

func renderHTMLTemplate(source string, data any) (string, error) {
	tmpl, err := template.New("email_html").Parse(source)
	if err != nil {
		return "", err
	}

	var buffer bytes.Buffer
	if err := tmpl.Execute(&buffer, data); err != nil {
		return "", err
	}
	return buffer.String(), nil
}

func renderTextTemplate(source string, data any) (string, error) {
	tmpl, err := texttemplate.New("email_text").Parse(source)
	if err != nil {
		return "", err
	}

	var buffer bytes.Buffer
	if err := tmpl.Execute(&buffer, data); err != nil {
		return "", err
	}
	return buffer.String(), nil
}

func newSESEmailProvider(ctx context.Context, cfg *config.Config) (EmailProvider, error) {
	if cfg == nil || cfg.EmailFrom == "" || cfg.AWSRegion == "" {
		return nil, ErrEmailNotConfigured
	}

	loadOptions := []func(*awsconfig.LoadOptions) error{
		awsconfig.WithRegion(cfg.AWSRegion),
	}

	if cfg.AWSAccessKeyID != "" && cfg.AWSSecretAccessKey != "" {
		loadOptions = append(loadOptions, awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			cfg.AWSAccessKeyID,
			cfg.AWSSecretAccessKey,
			cfg.AWSSessionToken,
		)))
	}

	awsCfg, err := awsconfig.LoadDefaultConfig(ctx, loadOptions...)
	if err != nil {
		return nil, err
	}

	return &sesEmailProvider{client: sesv2.NewFromConfig(awsCfg)}, nil
}

func (p *sesEmailProvider) SendEmail(ctx context.Context, input EmailMessage) error {
	if p == nil || p.client == nil {
		return ErrEmailNotConfigured
	}
	if input.From == "" || len(input.To) == 0 {
		return ErrEmailNotConfigured
	}

	_, err := p.client.SendEmail(ctx, &sesv2.SendEmailInput{
		FromEmailAddress: aws.String(input.From),
		Destination: &types.Destination{
			ToAddresses: input.To,
		},
		ReplyToAddresses: input.ReplyTo,
		Content: &types.EmailContent{
			Simple: &types.Message{
				Subject: &types.Content{
					Charset: aws.String("UTF-8"),
					Data:    aws.String(input.Subject),
				},
				Body: &types.Body{
					Html: &types.Content{
						Charset: aws.String("UTF-8"),
						Data:    aws.String(input.HTMLBody),
					},
					Text: &types.Content{
						Charset: aws.String("UTF-8"),
						Data:    aws.String(input.TextBody),
					},
				},
			},
		},
	})
	return err
}

func (p *noopEmailProvider) SendEmail(ctx context.Context, input EmailMessage) error {
	if p != nil && p.reason != nil {
		return p.reason
	}
	return ErrEmailNotConfigured
}

func FormatEmailDateTime(value time.Time) (string, string) {
	utc := value.UTC()
	return utc.Format("2006-01-02"), utc.Format("15:04 UTC")
}
