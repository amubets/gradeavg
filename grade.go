package main

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type Grade struct {
	Student    string
	Assignment string
	Score      float64
}

type Weights map[string]float64

type StudentAverage struct {
	Student string
	Average float64
}

func LoadWeights(path string) (Weights, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read weights: %w", err)
	}
	var raw map[string]float64
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parse weights: %w", err)
	}
	if len(raw) == 0 {
		return nil, errors.New("weights file has no assignments")
	}
	weights := make(Weights, len(raw))
	total := 0.0
	for name, weight := range raw {
		name = strings.TrimSpace(name)
		if name == "" {
			return nil, errors.New("weights contain an empty assignment name")
		}
		if weight < 0 {
			return nil, fmt.Errorf("weight for %q is negative", name)
		}
		weights[name] = weight
		total += weight
	}
	if total <= 0 {
		return nil, errors.New("weights must include at least one positive value")
	}
	return weights, nil
}

func LoadGrades(path string) ([]Grade, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open grades: %w", err)
	}
	defer f.Close()

	reader := csv.NewReader(f)
	reader.TrimLeadingSpace = true
	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	indexes := make(map[string]int, len(header))
	for i, name := range header {
		indexes[strings.ToLower(strings.TrimSpace(name))] = i
	}
	for _, name := range []string{"student", "assignment", "score"} {
		if _, ok := indexes[name]; !ok {
			return nil, fmt.Errorf("missing %q column", name)
		}
	}

	var grades []Grade
	line := 1
	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		line++
		if err != nil {
			return nil, fmt.Errorf("read row %d: %w", line, err)
		}
		if len(row) != len(header) {
			return nil, fmt.Errorf("row %d has %d fields, want %d", line, len(row), len(header))
		}
		student := strings.TrimSpace(row[indexes["student"]])
		assignment := strings.TrimSpace(row[indexes["assignment"]])
		if student == "" || assignment == "" {
			return nil, fmt.Errorf("row %d has empty student or assignment", line)
		}
		score, err := strconv.ParseFloat(strings.TrimSpace(row[indexes["score"]]), 64)
		if err != nil {
			return nil, fmt.Errorf("row %d score: %w", line, err)
		}
		if score < 0 || score > 100 {
			return nil, fmt.Errorf("row %d score %.2f outside 0..100", line, score)
		}
		grades = append(grades, Grade{Student: student, Assignment: assignment, Score: score})
	}
	if len(grades) == 0 {
		return nil, errors.New("grades file has no data rows")
	}
	return grades, nil
}

func WeightedAverages(grades []Grade, weights Weights) ([]StudentAverage, error) {
	type totals struct {
		weighted float64
		weight   float64
	}
	byStudent := make(map[string]*totals)
	var order []string
	for _, grade := range grades {
		weight, ok := weights[grade.Assignment]
		if !ok {
			return nil, fmt.Errorf("no weight for assignment %q", grade.Assignment)
		}
		if weight == 0 {
			continue
		}
		t, ok := byStudent[grade.Student]
		if !ok {
			t = &totals{}
			byStudent[grade.Student] = t
			order = append(order, grade.Student)
		}
		t.weighted += grade.Score * weight
		t.weight += weight
	}
	if len(order) == 0 {
		return nil, errors.New("no grades matched positive weights")
	}
	averages := make([]StudentAverage, 0, len(order))
	for _, student := range order {
		t := byStudent[student]
		if t.weight <= 0 {
			return nil, fmt.Errorf("student %q has no positive weights", student)
		}
		averages = append(averages, StudentAverage{
			Student: student,
			Average: t.weighted / t.weight,
		})
	}
	return averages, nil
}

func PrintAverages(w io.Writer, averages []StudentAverage) error {
	for _, avg := range averages {
		if _, err := fmt.Fprintf(w, "%s: %.2f\n", avg.Student, avg.Average); err != nil {
			return err
		}
	}
	return nil
}
