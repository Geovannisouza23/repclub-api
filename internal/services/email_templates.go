package services

const (
	emailTemplatePaymentConfirmation       = "payment_confirmation"
	emailTemplateBookingConfirmation       = "booking_confirmation"
	emailTemplatePasswordReset             = "password_reset"
	emailTemplateAdminPasswordChangeNotice = "admin_password_change_notification"
	emailTemplateContactFormMessage        = "contact_form_message"
)

type emailTemplateSet struct {
	Subject string
	HTML    string
	Text    string
}

var emailTemplates = map[string]emailTemplateSet{
	emailTemplatePaymentConfirmation: {
		Subject: "Payment confirmed for {{.PlanName}}",
		HTML: `
<html>
  <body style="margin:0; padding:0; background-color:#f3f4f6; font-family: Arial, sans-serif; color:#111111; line-height:1.6;">
    <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="background-color:#f3f4f6;">
      <tr>
        <td align="center" style="padding:24px 12px;">
          <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="600" style="width:600px; max-width:600px;">
            <tr>
              <td style="background:#111111; color:#ffffff; padding:18px 20px; border-radius:12px 12px 0 0;">
                <div style="font-size:16px; font-weight:700; letter-spacing:0.3px;">RepClub</div>
                <div style="font-size:12px; color:#d1d5db; margin-top:4px;">Payment confirmation</div>
              </td>
            </tr>
            <tr>
              <td style="background:#ffffff; padding:22px 20px; border-left:1px solid #e5e7eb; border-right:1px solid #e5e7eb;">
                <div style="font-size:20px; font-weight:700; margin:0 0 12px 0;">Payment confirmed</div>
                <div style="margin:0 0 10px 0;">Hello {{.UserName}},</div>
                <div style="margin:0 0 14px 0;">We confirmed your payment for <strong>{{.PlanName}}</strong>.</div>
                <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="border:1px solid #e5e7eb; border-radius:10px; overflow:hidden;">
                  <tr>
                    <td style="padding:10px 12px; background:#f9fafb; color:#6b7280; font-size:12px; font-weight:700; width:38%;">Amount</td>
                    <td style="padding:10px 12px; background:#ffffff; font-size:14px; font-weight:600;">{{.Amount}}</td>
                  </tr>
                  <tr>
                    <td style="padding:10px 12px; background:#f9fafb; color:#6b7280; font-size:12px; font-weight:700;">Payment date</td>
                    <td style="padding:10px 12px; background:#ffffff; font-size:14px;">{{.Date}}</td>
                  </tr>
                  <tr>
                    <td style="padding:10px 12px; background:#f9fafb; color:#6b7280; font-size:12px; font-weight:700;">Payment time</td>
                    <td style="padding:10px 12px; background:#ffffff; font-size:14px;">{{.Time}}</td>
                  </tr>
                  <tr>
                    <td style="padding:10px 12px; background:#f9fafb; color:#6b7280; font-size:12px; font-weight:700;">Valid until</td>
                    <td style="padding:10px 12px; background:#ffffff; font-size:14px;">{{.MembershipEndsAt}}</td>
                  </tr>
                </table>
                <div style="margin-top:14px; color:#6b7280; font-size:12px;">
                  Reference: <span style="font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, 'Liberation Mono', 'Courier New', monospace;">{{.PaymentID}}</span>
                </div>
                <div style="margin-top:16px;">See you at RepClub.</div>
              </td>
            </tr>
            <tr>
              <td style="background:#ffffff; padding:14px 20px; border:1px solid #e5e7eb; border-top:none; border-radius:0 0 12px 12px; color:#6b7280; font-size:12px;">
                If you have any questions, reply to this email.
              </td>
            </tr>
          </table>
        </td>
      </tr>
    </table>
  </body>
</html>`,
		Text: "Payment confirmed\n\nHello {{.UserName}},\n\nWe confirmed your payment for {{.PlanName}}.\nAmount: {{.Amount}}\nPayment date: {{.Date}}\nPayment time: {{.Time}}\nMembership valid until: {{.MembershipEndsAt}}\nPayment reference: {{.PaymentID}}\n",
	},
	emailTemplateBookingConfirmation: {
		Subject: "Booking confirmed for {{.Date}} at {{.Time}}",
		HTML: `
<html>
  <body style="margin:0; padding:0; background-color:#f3f4f6; font-family: Arial, sans-serif; color:#111111; line-height:1.6;">
    <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="background-color:#f3f4f6;">
      <tr>
        <td align="center" style="padding:24px 12px;">
          <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="600" style="width:600px; max-width:600px;">
            <tr>
              <td style="background:#111111; color:#ffffff; padding:18px 20px; border-radius:12px 12px 0 0;">
                <div style="font-size:16px; font-weight:700; letter-spacing:0.3px;">RepClub</div>
                <div style="font-size:12px; color:#d1d5db; margin-top:4px;">Booking confirmation</div>
              </td>
            </tr>
            <tr>
              <td style="background:#ffffff; padding:22px 20px; border-left:1px solid #e5e7eb; border-right:1px solid #e5e7eb;">
                <div style="font-size:20px; font-weight:700; margin:0 0 12px 0;">Booking confirmed</div>
                <div style="margin:0 0 10px 0;">Hello {{.UserName}},</div>
                <div style="margin:0 0 14px 0;">Your booking has been confirmed.</div>
                <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="border:1px solid #e5e7eb; border-radius:10px; overflow:hidden;">
                  <tr>
                    <td style="padding:10px 12px; background:#f9fafb; color:#6b7280; font-size:12px; font-weight:700; width:38%;">Date</td>
                    <td style="padding:10px 12px; background:#ffffff; font-size:14px; font-weight:600;">{{.Date}}</td>
                  </tr>
                  <tr>
                    <td style="padding:10px 12px; background:#f9fafb; color:#6b7280; font-size:12px; font-weight:700;">Time</td>
                    <td style="padding:10px 12px; background:#ffffff; font-size:14px;">{{.Time}}</td>
                  </tr>
                  <tr>
                    <td style="padding:10px 12px; background:#f9fafb; color:#6b7280; font-size:12px; font-weight:700;">Trainer</td>
                    <td style="padding:10px 12px; background:#ffffff; font-size:14px;">{{.Trainer}}</td>
                  </tr>
                  <tr>
                    <td style="padding:10px 12px; background:#f9fafb; color:#6b7280; font-size:12px; font-weight:700;">Details</td>
                    <td style="padding:10px 12px; background:#ffffff; font-size:14px;">{{.BookingDetails}}</td>
                  </tr>
                </table>
                <div style="margin-top:14px; color:#6b7280; font-size:12px;">
                  Reference: <span style="font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, 'Liberation Mono', 'Courier New', monospace;">{{.BookingID}}</span>
                </div>
              </td>
            </tr>
            <tr>
              <td style="background:#ffffff; padding:14px 20px; border:1px solid #e5e7eb; border-top:none; border-radius:0 0 12px 12px; color:#6b7280; font-size:12px;">
                Need to change something? Reply to this email and we’ll help.
              </td>
            </tr>
          </table>
        </td>
      </tr>
    </table>
  </body>
</html>`,
		Text: "Booking confirmed\n\nHello {{.UserName}},\n\nYour booking has been confirmed.\nDate: {{.Date}}\nTime: {{.Time}}\nTrainer: {{.Trainer}}\nBooking details: {{.BookingDetails}}\nBooking reference: {{.BookingID}}\n",
	},
	emailTemplatePasswordReset: {
		Subject: "Your temporary password",
		HTML: `
<html>
  <body style="margin:0; padding:0; background-color:#f3f4f6; font-family: Arial, sans-serif; color:#111111; line-height:1.6;">
    <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="background-color:#f3f4f6;">
      <tr>
        <td align="center" style="padding:24px 12px;">
          <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="600" style="width:600px; max-width:600px;">
            <tr>
              <td style="background:#111111; color:#ffffff; padding:18px 20px; border-radius:12px 12px 0 0;">
                <div style="font-size:16px; font-weight:700; letter-spacing:0.3px;">RepClub</div>
                <div style="font-size:12px; color:#d1d5db; margin-top:4px;">Account security</div>
              </td>
            </tr>
            <tr>
              <td style="background:#ffffff; padding:22px 20px; border-left:1px solid #e5e7eb; border-right:1px solid #e5e7eb;">
                <div style="font-size:20px; font-weight:700; margin:0 0 12px 0;">Password reset</div>
                <div style="margin:0 0 10px 0;">Hello {{.UserName}},</div>
                <div style="margin:0 0 14px 0;">We generated a temporary password for your account.</div>
                <div style="border:1px solid #e5e7eb; border-radius:10px; padding:14px 12px; background:#f9fafb;">
                  <div style="color:#6b7280; font-size:12px; font-weight:700; margin-bottom:6px;">Temporary password</div>
                  <div style="font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, 'Liberation Mono', 'Courier New', monospace; font-size:18px; font-weight:700; letter-spacing:0.6px; color:#111111;">{{.TemporaryPassword}}</div>
                </div>
                <div style="margin-top:14px; color:#6b7280; font-size:12px;">Requested on {{.Date}} at {{.Time}}.</div>
                <div style="margin-top:12px;">Please log in and change it as soon as possible.</div>
              </td>
            </tr>
            <tr>
              <td style="background:#ffffff; padding:14px 20px; border:1px solid #e5e7eb; border-top:none; border-radius:0 0 12px 12px; color:#6b7280; font-size:12px;">
                If you didn’t request this, contact support immediately.
              </td>
            </tr>
          </table>
        </td>
      </tr>
    </table>
  </body>
</html>`,
		Text: "Password reset\n\nHello {{.UserName}},\n\nWe generated a temporary password for your account: {{.TemporaryPassword}}\nRequested on {{.Date}} at {{.Time}}.\nPlease log in and change it as soon as possible.\n",
	},
	emailTemplateAdminPasswordChangeNotice: {
		Subject: "Your password was reset by an administrator",
		HTML: `
<html>
  <body style="margin:0; padding:0; background-color:#f3f4f6; font-family: Arial, sans-serif; color:#111111; line-height:1.6;">
    <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="background-color:#f3f4f6;">
      <tr>
        <td align="center" style="padding:24px 12px;">
          <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="600" style="width:600px; max-width:600px;">
            <tr>
              <td style="background:#111111; color:#ffffff; padding:18px 20px; border-radius:12px 12px 0 0;">
                <div style="font-size:16px; font-weight:700; letter-spacing:0.3px;">RepClub</div>
                <div style="font-size:12px; color:#d1d5db; margin-top:4px;">Account security</div>
              </td>
            </tr>
            <tr>
              <td style="background:#ffffff; padding:22px 20px; border-left:1px solid #e5e7eb; border-right:1px solid #e5e7eb;">
                <div style="font-size:20px; font-weight:700; margin:0 0 12px 0;">Administrator password reset</div>
                <div style="margin:0 0 10px 0;">Hello {{.UserName}},</div>
                <div style="margin:0 0 14px 0;">An administrator reset your password on {{.Date}} at {{.Time}}.</div>
                <div style="border:1px solid #e5e7eb; border-radius:10px; padding:14px 12px; background:#f9fafb;">
                  <div style="color:#6b7280; font-size:12px; font-weight:700; margin-bottom:6px;">Temporary password</div>
                  <div style="font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, 'Liberation Mono', 'Courier New', monospace; font-size:18px; font-weight:700; letter-spacing:0.6px; color:#111111;">{{.TemporaryPassword}}</div>
                </div>
                <div style="margin-top:12px;">If you did not expect this change, contact support immediately.</div>
              </td>
            </tr>
            <tr>
              <td style="background:#ffffff; padding:14px 20px; border:1px solid #e5e7eb; border-top:none; border-radius:0 0 12px 12px; color:#6b7280; font-size:12px;">
                This is an automated message—please don’t share your password.
              </td>
            </tr>
          </table>
        </td>
      </tr>
    </table>
  </body>
</html>`,
		Text: "Administrator password reset\n\nHello {{.UserName}},\n\nAn administrator reset your password on {{.Date}} at {{.Time}}.\nTemporary password: {{.TemporaryPassword}}\nIf you did not expect this change, contact support immediately.\n",
	},
	emailTemplateContactFormMessage: {
		Subject: "Contact form message from {{.UserName}}",
		HTML: `
<html>
  <body style="margin:0; padding:0; background-color:#f3f4f6; font-family: Arial, sans-serif; color:#111111; line-height:1.6;">
    <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="background-color:#f3f4f6;">
      <tr>
        <td align="center" style="padding:24px 12px;">
          <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="600" style="width:600px; max-width:600px;">
            <tr>
              <td style="background:#111111; color:#ffffff; padding:18px 20px; border-radius:12px 12px 0 0;">
                <div style="font-size:16px; font-weight:700; letter-spacing:0.3px;">RepClub</div>
                <div style="font-size:12px; color:#d1d5db; margin-top:4px;">New contact message</div>
              </td>
            </tr>
            <tr>
              <td style="background:#ffffff; padding:22px 20px; border-left:1px solid #e5e7eb; border-right:1px solid #e5e7eb;">
                <div style="font-size:20px; font-weight:700; margin:0 0 12px 0;">Contact form message</div>
                <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="border:1px solid #e5e7eb; border-radius:10px; overflow:hidden; margin-bottom:14px;">
                  <tr>
                    <td style="padding:10px 12px; background:#f9fafb; color:#6b7280; font-size:12px; font-weight:700; width:38%;">Name</td>
                    <td style="padding:10px 12px; background:#ffffff; font-size:14px; font-weight:600;">{{.UserName}}</td>
                  </tr>
                  <tr>
                    <td style="padding:10px 12px; background:#f9fafb; color:#6b7280; font-size:12px; font-weight:700;">Email</td>
                    <td style="padding:10px 12px; background:#ffffff; font-size:14px;">{{.UserEmail}}</td>
                  </tr>
                  <tr>
                    <td style="padding:10px 12px; background:#f9fafb; color:#6b7280; font-size:12px; font-weight:700;">Date</td>
                    <td style="padding:10px 12px; background:#ffffff; font-size:14px;">{{.Date}}</td>
                  </tr>
                  <tr>
                    <td style="padding:10px 12px; background:#f9fafb; color:#6b7280; font-size:12px; font-weight:700;">Time</td>
                    <td style="padding:10px 12px; background:#ffffff; font-size:14px;">{{.Time}}</td>
                  </tr>
                  <tr>
                    <td style="padding:10px 12px; background:#f9fafb; color:#6b7280; font-size:12px; font-weight:700;">Subject</td>
                    <td style="padding:10px 12px; background:#ffffff; font-size:14px;">{{.Subject}}</td>
                  </tr>
                </table>
                <div style="border:1px solid #e5e7eb; border-radius:10px; padding:14px 12px; background:#ffffff;">
                  <div style="color:#6b7280; font-size:12px; font-weight:700; margin-bottom:6px;">Message</div>
                  <div style="white-space:pre-wrap; font-size:14px; color:#111111;">{{.Message}}</div>
                </div>
              </td>
            </tr>
            <tr>
              <td style="background:#ffffff; padding:14px 20px; border:1px solid #e5e7eb; border-top:none; border-radius:0 0 12px 12px; color:#6b7280; font-size:12px;">
                Reply-to is set to the sender’s email.
              </td>
            </tr>
          </table>
        </td>
      </tr>
    </table>
  </body>
</html>`,
		Text: "New contact form message\n\nName: {{.UserName}}\nEmail: {{.UserEmail}}\nDate: {{.Date}}\nTime: {{.Time}}\nSubject: {{.Subject}}\n\n{{.Message}}\n",
	},
}
