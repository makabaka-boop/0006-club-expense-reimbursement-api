package model

import "testing"

func TestCanTransition(t *testing.T) {
	valid := [][2]string{
		{StatusDraft, StatusSubmitted},
		{StatusSubmitted, StatusApproved},
		{StatusSubmitted, StatusRejected},
		{StatusRejected, StatusDraft},
		{StatusApproved, StatusPaid},
		{StatusPaid, StatusArchived},
	}
	for _, p := range valid {
		if !CanTransition(p[0], p[1]) {
			t.Errorf("expected %s -> %s to be allowed", p[0], p[1])
		}
	}

	invalid := [][2]string{
		{StatusDraft, StatusApproved},
		{StatusDraft, StatusArchived},
		{StatusSubmitted, StatusDraft},
		{StatusApproved, StatusSubmitted},
		{StatusApproved, StatusArchived},
		{StatusPaid, StatusApproved},
		{StatusArchived, StatusDraft},
		{StatusArchived, StatusPaid},
		{StatusRejected, StatusApproved},
		{StatusRejected, StatusPaid},
	}
	for _, p := range invalid {
		if CanTransition(p[0], p[1]) {
			t.Errorf("expected %s -> %s to be rejected", p[0], p[1])
		}
	}
}
