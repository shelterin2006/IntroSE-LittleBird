package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	questdev "littlebird/server/modules/quests/dev"
)

type questConfig struct {
	questDefinition
	SignalCheck *questDefinition `json:"signalCheck"`
	RoutePatrol *questDefinition `json:"routePatrol"`
}

type questDefinition struct {
	CheckpointLessonIDs []string `json:"checkpointLessonIds"`
	Activation          struct {
		LessonID              string `json:"lessonId"`
		MinimumCorrectPercent *int   `json:"minimumCorrectPercent"`
	} `json:"activation"`
}

func readQuestConfig(path string) ([]questdev.AutomaticQuest, error) {
	if path == "" {
		return nil, errors.New("staging requires --quest-config")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open Quest config: %w", err)
	}
	defer file.Close()
	config, err := decodeQuestConfig(file)
	if err != nil {
		return nil, err
	}
	return config.automaticQuests()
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
	if _, err := config.automaticQuests(); err != nil {
		return questConfig{}, err
	}
	return config, nil
}

func (config questConfig) automaticQuests() ([]questdev.AutomaticQuest, error) {
	definition := &config.questDefinition
	if definition.CheckpointLessonIDs == nil && definition.Activation.LessonID == "" && definition.Activation.MinimumCorrectPercent == nil {
		definition = nil
	}
	var catalog []questdev.AutomaticQuest
	for _, candidate := range []struct {
		sample questdev.SampleQuest
		data   *questDefinition
	}{
		{questdev.DispatchTraining, definition},
		{questdev.SignalCheck, config.SignalCheck},
		{questdev.RoutePatrol, config.RoutePatrol},
	} {
		if candidate.data == nil {
			continue
		}
		entry := candidate.data
		minimum := entry.Activation.MinimumCorrectPercent
		if len(entry.CheckpointLessonIDs) != 2 || entry.Activation.LessonID == "" ||
			minimum == nil || *minimum < 0 || *minimum > 100 {
			return nil, fmt.Errorf("%s requires two checkpoints, a prerequisite lesson and an explicit score from 0 to 100", candidate.sample)
		}
		catalog = append(catalog, questdev.AutomaticQuest{
			Sample:              candidate.sample,
			CheckpointLessonIDs: [2]string(entry.CheckpointLessonIDs),
			Activation: questdev.ActivationRule{
				PrerequisiteLessonID:  entry.Activation.LessonID,
				MinimumCorrectPercent: *minimum,
			},
		})
	}
	if len(catalog) == 0 {
		return nil, errors.New("Quest config requires at least one sample")
	}
	return catalog, nil
}
