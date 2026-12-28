package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"testing"
)

type trialXPRecord struct {
	Nonce   string      `json:"nonce"`
	Seed    int64       `json:"seed"`
	Founder string      `json:"founder"`
	Name    string      `json:"name"`
	Reserve bandReserve `json:"reserve"`
}

func trialReserveID(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func trialRecord(f *fieldSession, hold bandReserve) ([]byte, error) {
	return json.Marshal(trialXPRecord{Nonce: rand.Text(), Seed: f.Seed, Founder: f.Founder, Name: f.FounderName, Reserve: hold})
}

func trialAmount(active, held int) (trialXPAmount, error) {
	if active < 0 || held < 0 || held > math.MaxInt-active {
		return trialXPAmount{}, errors.New("invalid trial balance")
	}
	return trialXPAmount{Active: active, Held: held, Earned: active + held}, nil
}

func (f *fieldSession) trialXPBalance(raw []byte) (trialXPReport, error) {
	var entry trialXPRecord
	if len(f.rules.Levels) != 20 || f.CurveVersion != 1 || f.TrialReserveID != trialReserveID(raw) {
		return trialXPReport{}, errors.New("trial reserve does not match this save")
	}
	if err := json.Unmarshal(raw, &entry); err != nil {
		return trialXPReport{}, err
	}
	r := entry.Reserve
	if entry.Nonce == "" || entry.Seed != f.Seed || entry.Founder != f.Founder || entry.Name != f.FounderName || r.Version != 1 || r.Ceiling != f.rules.Levels[14] || r.Heroes == nil {
		return trialXPReport{}, errors.New("unexpected trial reserve identity or curve")
	}
	company, err := trialAmount(f.Progress.XP, r.Company)
	if err != nil {
		return trialXPReport{}, err
	}
	credit, err := trialAmount(f.XPCredit, r.Credit)
	if err != nil {
		return trialXPReport{}, err
	}
	if credit.Earned > r.Ceiling || r.Company > 0 && company.Active < r.Ceiling || r.Credit > 0 && company.Active < r.Ceiling-credit.Active {
		return trialXPReport{}, errors.New("unexpected trial progression")
	}
	for id, held := range r.Heroes {
		if held <= 0 || held > r.Company || f.Masteries[id].Training < r.Ceiling {
			return trialXPReport{}, fmt.Errorf("invalid reserve for %q", id)
		}
	}
	heroes := make(map[string]trialXPAmount, len(f.Masteries))
	for id, m := range f.Masteries {
		h, err := trialAmount(m.Training, r.Heroes[id])
		if err != nil || h.Earned > company.Earned {
			return trialXPReport{}, fmt.Errorf("invalid training for %q", id)
		}
		heroes[id] = h
	}
	return trialXPReport{Company: company, Credit: credit, Heroes: heroes}, nil
}

func TestTrialXPBalance(t *testing.T) {
	f := marchingTrio(t)
	f.awardXP(8605 - f.Progress.XP)
	oldXP := f.Progress.XP
	trial, r := separateReserve(t, f)
	raw, err := trialRecord(trial, r)
	if err != nil {
		t.Fatal(err)
	}
	trial.TrialReserveID = trialReserveID(raw)
	if _, err = trial.trialXPBalance(raw); err == nil {
		t.Fatal("reported trial balances under live rules")
	}
	proposeTwenty(t, trial)
	b, err := trial.trialXPBalance(raw)
	if err != nil || b.Company.Earned != oldXP || b.Company.Held == 0 || b.Heroes["alden"].Earned != f.Masteries["alden"].Training {
		t.Fatal("incorrect initial balance", b, err)
	}
	other, err := trialRecord(trial, r)
	if err != nil {
		t.Fatal(err)
	}
	for _, wrong := range [][]byte{nil, other, append([]byte(" "), raw...)} {
		if _, err = trial.trialXPBalance(wrong); err == nil {
			t.Fatal("accepted unrelated or changed reserve")
		}
	}
	trial.awardXP(300)
	later, err := trial.trialXPBalance(raw)
	if err != nil || later.Company.Earned != oldXP+300 || later.Company.Held != b.Company.Held || later.Heroes["alden"].Earned != b.Heroes["alden"].Earned+300 {
		t.Fatal("incorrect earned balance", later, err)
	}
	trial.Seed++
	if _, err = trial.trialXPBalance(raw); err == nil {
		t.Fatal("accepted another world")
	}
}
