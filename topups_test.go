package paysafe_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	paysafe "github.com/AmDev255/paysafe-go"
)

const topupID = "pay_01KD7Q2M8XN4T6R9V3B5C7E1FH"

func topupBody(id string) map[string]any {
	return map[string]any{
		"id": id, "object": "topup", "status": "created", "amount": 500000, "currency": "TZS",
		"fee": nil, "net": nil, "phone": "+255712345000", "prompt": false, "checkout": nil,
		"reference": "FLOAT-DEC-03", "description": "Balance top-up", "failure": nil, "livemode": false,
		"expires_at": "2026-12-03T10:30:00.000Z", "succeeded_at": nil,
		"created_at": "2026-12-03T10:00:00.000Z", "updated_at": "2026-12-03T10:00:00.000Z",
	}
}

func TestTopupCreateSendsDocumentedRequest(t *testing.T) {
	c, ft, _ := newClient(t, 4)
	ft.JSON(202, topupBody(topupID), nil)
	got, err := c.Topups.Create(context.Background(), paysafe.CreateTopupParams{Amount: 500000, Phone: "+255712345000", Prompt: paysafe.Bool(false), Reference: "FLOAT-DEC-03"}, &paysafe.RequestOptions{IdempotencyKey: "topup-1"})
	if err != nil {
		t.Fatal(err)
	}
	req := ft.Requests[0]
	if req.Method != "POST" || req.URL.Path != "/v1/topups" || req.Header.Get("Idempotency-Key") != "topup-1" {
		t.Fatalf("request %s %s key=%q", req.Method, req.URL.Path, req.Header.Get("Idempotency-Key"))
	}
	var sent map[string]any
	if err := json.Unmarshal(ft.LastBody(), &sent); err != nil {
		t.Fatal(err)
	}
	if len(sent) != 4 || sent["amount"] != float64(500000) || sent["phone"] != "+255712345000" || sent["prompt"] != false || sent["reference"] != "FLOAT-DEC-03" {
		t.Fatalf("body %v", sent)
	}
	if got.ID != topupID || got.Object != "topup" || got.Fee != nil || got.Net != nil || got.Checkout != nil || got.Prompt || got.LastResponse == nil {
		t.Fatalf("parsed %+v", got)
	}
}

func TestTopupCreateOmitsPromptAndGeneratesKey(t *testing.T) {
	c, ft, _ := newClient(t, 4)
	ft.JSON(202, topupBody(topupID), nil)
	if _, err := c.Topups.Create(context.Background(), paysafe.CreateTopupParams{Amount: 5000, Phone: "+255712345000"}, nil); err != nil {
		t.Fatal(err)
	}
	if ft.Requests[0].Header.Get("Idempotency-Key") == "" {
		t.Fatal("expected a generated Idempotency-Key")
	}
	var sent map[string]any
	_ = json.Unmarshal(ft.LastBody(), &sent)
	if _, ok := sent["prompt"]; ok {
		t.Fatalf("prompt should be omitted: %v", sent)
	}
}

func TestTopupCreateValidatesBeforeSending(t *testing.T) {
	bad := []paysafe.CreateTopupParams{
		{Amount: 999, Phone: "+255712345000"},
		{Amount: 10_000_001, Phone: "+255712345000"},
		{Amount: 5000, Phone: "0712345000"},
		{Amount: 5000, Phone: "+255712345000", Currency: "USD"},
		{Amount: 5000, Phone: "+255712345000", ExpiresIn: 59},
		{Amount: 5000, Phone: "+255712345000", ExpiresIn: 86401},
	}
	for i, p := range bad {
		c, ft, _ := newClient(t, 4)
		_, err := c.Topups.Create(context.Background(), p, nil)
		var ie *paysafe.InvalidRequestError
		if !errors.As(err, &ie) || len(ft.Requests) != 0 {
			t.Fatalf("case %d: err=%v requests=%d", i, err, len(ft.Requests))
		}
	}
}

func TestTopupGetExposesCheckout(t *testing.T) {
	c, ft, _ := newClient(t, 4)
	body := topupBody(topupID)
	body["status"] = "requires_action"
	body["checkout"] = map[string]any{"pay_token": "80008000", "qr": "000201010212", "url": nil}
	ft.JSON(200, body, nil)
	got, err := c.Topups.Get(context.Background(), topupID, nil)
	if err != nil {
		t.Fatal(err)
	}
	req := ft.Requests[0]
	if req.Method != "GET" || req.URL.Path != "/v1/topups/"+topupID || req.Header.Get("Idempotency-Key") != "" {
		t.Fatalf("request %s %s", req.Method, req.URL.Path)
	}
	if got.Checkout == nil || got.Checkout.PayToken == nil || *got.Checkout.PayToken != "80008000" || got.Checkout.URL != nil {
		t.Fatalf("checkout %+v", got.Checkout)
	}
}

func TestTopupGetRejectsBadID(t *testing.T) {
	c, ft, _ := newClient(t, 4)
	if _, err := c.Topups.Get(context.Background(), "../payments", nil); err == nil || len(ft.Requests) != 0 {
		t.Fatalf("err=%v", err)
	}
}

func TestTopupListAutoPages(t *testing.T) {
	c, ft, _ := newClient(t, 4)
	ft.JSON(200, map[string]any{"object": "list", "data": []any{topupBody("pay_1")}, "has_more": true, "next_cursor": "c2"}, nil)
	ft.JSON(200, map[string]any{"object": "list", "data": []any{topupBody("pay_2")}, "has_more": false, "next_cursor": nil}, nil)
	page, err := c.Topups.List(context.Background(), paysafe.ListTopupsParams{Limit: 1}, nil)
	if err != nil || len(page.Data) != 1 || !page.HasMore {
		t.Fatalf("%v %v", page, err)
	}
	all, err := page.All(context.Background())
	if err != nil || len(all) != 2 || all[0].ID != "pay_1" || all[1].ID != "pay_2" {
		t.Fatalf("%v %v", all, err)
	}
	if ft.Requests[0].URL.Path != "/v1/topups" || ft.Requests[1].URL.RawQuery != "cursor=c2&limit=1" {
		t.Fatalf("requests %s %s", ft.Requests[0].URL.Path, ft.Requests[1].URL.RawQuery)
	}
}
