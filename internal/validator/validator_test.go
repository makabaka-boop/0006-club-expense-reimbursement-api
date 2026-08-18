package validator

import "testing"

func validCreate() *CreateInput {
	return &CreateInput{
		ClubID:       1,
		ApplicantID:  1,
		ActivityName: "迎新晚会",
		ActivityDate: "2025-01-10",
		ReceiptURL:   "https://example.com/r.png",
		Items: []CreateItemInput{
			{Category: "活动用品", Amount: 15000, OccurredDate: "2025-01-09"},
		},
	}
}

func TestValidateCreateOK(t *testing.T) {
	total, items, err := ValidateCreate(validCreate())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total != 15000 {
		t.Errorf("total = %d, want 15000", total)
	}
	if len(items) != 1 {
		t.Errorf("items len = %d, want 1", len(items))
	}
}

func TestValidateCreateMissingReceipt(t *testing.T) {
	in := validCreate()
	in.ReceiptURL = ""
	if _, _, err := ValidateCreate(in); err == nil {
		t.Fatal("expected error for missing receipt_url")
	}
}

func TestValidateCreateMissingActivityDate(t *testing.T) {
	in := validCreate()
	in.ActivityDate = ""
	if _, _, err := ValidateCreate(in); err == nil {
		t.Fatal("expected error for missing activity_date")
	}
}

func TestValidateCreateNonPositiveAmount(t *testing.T) {
	in := validCreate()
	in.Items[0].Amount = 0
	if _, _, err := ValidateCreate(in); err == nil {
		t.Fatal("expected error for zero amount")
	}
	in.Items[0].Amount = -100
	if _, _, err := ValidateCreate(in); err == nil {
		t.Fatal("expected error for negative amount")
	}
}

func TestValidateCreateMissingCategory(t *testing.T) {
	in := validCreate()
	in.Items[0].Category = ""
	if _, _, err := ValidateCreate(in); err == nil {
		t.Fatal("expected error for missing category")
	}
}

func TestValidateCreateBadDate(t *testing.T) {
	in := validCreate()
	in.ActivityDate = "2025/01/10"
	if _, _, err := ValidateCreate(in); err == nil {
		t.Fatal("expected error for malformed date")
	}
}
