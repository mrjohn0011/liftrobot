package main

import (
	"context"
	"encoding/json"
	"fmt"
)

type ScriptCmd struct {
	Name      string
	RawParams json.RawMessage
}

type ScriptDeps struct {
	Broker *RobotBroker
	Video *VideoServer
}

type Script interface {
	Run(ctx context.Context, cmd ScriptCmd, deps ScriptDeps) error
}

var scriptRegistry = map[string]Script{
	"find_marker": &FindMarkerScript{},
}

func parseScriptCmd(raw []byte) (ScriptCmd, error) {
	var envelope struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return ScriptCmd{}, fmt.Errorf("parse script cmd: %w", err)
	}
	if envelope.Name == "" {
		return ScriptCmd{}, fmt.Errorf("script command missing 'name' field")
	}
	return ScriptCmd{
		Name:      envelope.Name,
		RawParams: json.RawMessage(raw),
	}, nil
}
