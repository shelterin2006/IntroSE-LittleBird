package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
)

type questConfig struct {
	CheckpointLessonIDs []string `json:"checkpointLessonIds"`
	Activation          struct {
		LessonID              string `json:"lessonId"`
		MinimumCorrectPercent *int   `json:"minimumCorrectPercent"`
	} `json:"activation"`
}

func readQuestConfig(path string) (questConfig, error) {
	if path == "" {
		return questConfig{}, errors.New("staging requires --quest-config")
	}
	file, err := os.Open(path)
	if err != nil {
		return questConfig{}, fmt.Errorf("open Quest config: %w", err)
	}
	defer file.Close()
	return decodeQuestConfig(file)
}

func decodeQuestConfig(reader io.Reader) (questConfig, error) {
	var config questConfig
	decoder := json.NewDecoder(reader)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&config); err != nil {
		return questConfig{}, fmt.Errorf("decode Quest config: %w", err)
	}
	if err := decoder.Decode(new(json.RawMessage)); !errors.Is(err, io.EOF) {
		return questConfig{}, errors.New("Quest config must contain exactly one JSON object")
	}
	minimum := config.Activation.MinimumCorrectPercent
	if len(config.CheckpointLessonIDs) != 2 || config.Activation.LessonID == "" ||
		minimum == nil || *minimum < 0 || *minimum > 100 {
		return questConfig{}, errors.New("Quest config requires two checkpoints, a prerequisite lesson and an explicit score from 0 to 100")
	}
	return config, nil
}
