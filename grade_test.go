package main

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestWeightedAverages(t *testing.T) {
	tests := []struct {
		name    string
		grades  []Grade
		weights Weights
		want    []StudentAverage
		wantErr bool
	}{
		{
			name: "weighted average",
			grades: []Grade{
				{Student: "ada", Assignment: "quiz", Score: 90},
				{Student: "ada", Assignment: "exam", Score: 80},
				{Student: "grace", Assignment: "quiz", Score: 70},
				{Student: "grace", Assignment: "exam", Score: 100},
			},
			weights: Weights{"quiz": 0.4, "exam": 0.6},
			want: []StudentAverage{
				{Student: "ada", Average: 84},
				{Student: "grace", Average: 88},
			},
		},
		{
			name: "zero weight is skipped",
			grades: []Grade{
				{Student: "ada", Assignment: "quiz", Score: 50},
				{Student: "ada", Assignment: "exam", Score: 90},
			},
			weights: Weights{"quiz": 0, "exam": 1},
			want:    []StudentAverage{{Student: "ada", Average: 90}},
		},
		{
			name: "missing weight",
			grades: []Grade{
				{Student: "ada", Assignment: "quiz", Score: 90},
			},
			weights: Weights{"exam": 1},
			wantErr: true,
		},
		{
			name: "no positive weight",
			grades: []Grade{
				{Student: "ada", Assignment: "quiz", Score: 90},
			},
			weights: Weights{"quiz": 0},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := WeightedAverages(tt.grades, tt.weights)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}
			if err != nil {
				t.Fatalf("WeightedAverages() error = %v", err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("got %d averages, want %d", len(got), len(tt.want))
			}
			for i := range tt.want {
				if got[i].Student != tt.want[i].Student {
					t.Errorf("student %d = %q, want %q", i, got[i].Student, tt.want[i].Student)
				}
				if math.Abs(got[i].Average-tt.want[i].Average) > 1e-9 {
					t.Errorf("average %d = %.4f, want %.4f", i, got[i].Average, tt.want[i].Average)
				}
			}
		})
	}
}

func TestLoadWeights(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "weights.json")
	if err := os.WriteFile(path, []byte(`{"quiz": 0.4, "exam": 0.6}`), 0o644); err != nil {
		t.Fatal(err)
	}
	weights, err := LoadWeights(path)
	if err != nil {
		t.Fatalf("LoadWeights() error = %v", err)
	}
	if weights["quiz"] != 0.4 || weights["exam"] != 0.6 {
		t.Fatalf("unexpected weights: %#v", weights)
	}
}

func TestLoadWeightsRejectsNegative(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "weights.json")
	if err := os.WriteFile(path, []byte(`{"quiz": -1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadWeights(path); err == nil {
		t.Fatal("expected an error for negative weight")
	}
}
