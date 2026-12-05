package paysafe

import "context"

const (
	MinTopupAmount = 1000
	MaxTopupAmount = 10_000_000
)

type Topups struct{ c *Client }

// Topup is a payment into your own project balance. Its ID is the ID of the underlying payment (pay_…).
type Topup struct {
	ID           string         `json:"id"`
	Object       string         `json:"object"`
	Status       string         `json:"status"`
	Amount       int64          `json:"amount"`
	Currency     string         `json:"currency"`
	Fee          *int64         `json:"fee"`
	Net          *int64         `json:"net"`
	Phone        *string        `json:"phone"`
	Prompt       bool           `json:"prompt"`
	Checkout     *TopupCheckout `json:"checkout"`
	Reference    *string        `json:"reference"`
	Description  *string        `json:"description"`
	Failure      *TopupFailure  `json:"failure"`
	Livemode     bool           `json:"livemode"`
	ExpiresAt    *string        `json:"expires_at"`
	SucceededAt  *string        `json:"succeeded_at"`
	CreatedAt    string         `json:"created_at"`
	UpdatedAt    string         `json:"updated_at"`
	LastResponse *Response      `json:"-"`
}

// TopupCheckout holds the ways to pay a top-up; it is nil in the first response and filled a moment later.
type TopupCheckout struct {
	PayToken *string `json:"pay_token"`
	QR       *string `json:"qr"`
	URL      *string `json:"url"`
}

type TopupFailure struct {
	Code    *string `json:"code"`
	Message *string `json:"message"`
}

type CreateTopupParams struct {
	Amount int64  `json:"amount"`
	Phone  string `json:"phone"`
	// Prompt pushes a mobile-money prompt to Phone. Nil sends nothing and the API default (true) applies;
	// paysafe.Bool(false) opens the order only.
	Prompt      *bool  `json:"prompt,omitempty"`
	Currency    string `json:"currency,omitempty"`
	Reference   string `json:"reference,omitempty"`
	Description string `json:"description,omitempty"`
	ExpiresIn   int    `json:"expires_in,omitempty"` // seconds, 60 to 86400
}

type ListTopupsParams struct {
	Limit  int
	Cursor string
}

func (p *CreateTopupParams) validate() error {
	if err := validateAmount(p.Amount, MinTopupAmount, MaxTopupAmount, "amount"); err != nil {
		return err
	}
	if err := validatePhone(p.Phone, "phone"); err != nil {
		return err
	}
	if err := validateEnum(p.Currency, "currency", []string{"TZS"}); err != nil {
		return err
	}
	if err := validateOptString(p.Reference, "reference", 1, 120); err != nil {
		return err
	}
	if err := validateOptString(p.Description, "description", 1, 255); err != nil {
		return err
	}
	if p.ExpiresIn != 0 {
		if err := validateAmount(int64(p.ExpiresIn), 60, 86400, "expires_in"); err != nil {
			return err
		}
	}
	return nil
}

// Create opens a top-up into your own balance (202 Accepted). An Idempotency-Key is generated when opts has none.
func (r *Topups) Create(ctx context.Context, params CreateTopupParams, opts *RequestOptions) (*Topup, error) {
	if err := params.validate(); err != nil {
		return nil, err
	}
	resp, err := r.c.do(ctx, "POST", apiPath("topups"), nil, params, withKey(opts))
	if err != nil {
		return nil, err
	}
	var out Topup
	if err := decode(resp, &out); err != nil {
		return nil, err
	}
	out.LastResponse = resp
	return &out, nil
}

func (r *Topups) List(ctx context.Context, params ListTopupsParams, opts *RequestOptions) (*Page[Topup], error) {
	q, err := listQuery(params.Limit, params.Cursor)
	if err != nil {
		return nil, err
	}
	resp, err := r.c.do(ctx, "GET", apiPath("topups"), q, nil, opts)
	if err != nil {
		return nil, err
	}
	return pageFromResponse[Topup](resp, func(ctx context.Context, cursor string) (*Page[Topup], error) {
		next := params
		next.Cursor = cursor
		return r.List(ctx, next, opts)
	})
}

func (r *Topups) Get(ctx context.Context, id string, opts *RequestOptions) (*Topup, error) {
	if err := validateID(id, "id"); err != nil {
		return nil, err
	}
	resp, err := r.c.do(ctx, "GET", apiPath("topups", id), nil, nil, opts)
	if err != nil {
		return nil, err
	}
	var out Topup
	if err := decode(resp, &out); err != nil {
		return nil, err
	}
	out.LastResponse = resp
	return &out, nil
}
