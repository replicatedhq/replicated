// Adapted from doomerlabs/doomer cmd/scan_cbom.go at 48f2e8d8e254
// under the Apache License, Version 2.0 (https://www.apache.org/licenses/LICENSE-2.0).
// This renderer records the Replicated PQC integration’s diff assessment.
package doomerpqc

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"

	"github.com/replicatedhq/replicated/pkg/kotsclient"
)

const cbomSchema = "https://cyclonedx.org/schema/bom-1.6.schema.json"

type cbomProperty struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type cbomComponent struct {
	Type string `json:"type"`
	Name string `json:"name"`
}

type cbomTools struct {
	Components []cbomComponent `json:"components"`
}

type cbomMetadata struct {
	Tools      cbomTools      `json:"tools"`
	Properties []cbomProperty `json:"properties"`
}

type cbomComposition struct {
	Aggregate string `json:"aggregate"`
}

type pqcCBOM struct {
	Schema       string            `json:"$schema"`
	Format       string            `json:"bomFormat"`
	SpecVersion  string            `json:"specVersion"`
	Version      int               `json:"version"`
	Metadata     cbomMetadata      `json:"metadata"`
	Components   []cbomComponent   `json:"components"`
	Compositions []cbomComposition `json:"compositions"`
}

func cbomProp(name, value string) cbomProperty {
	return cbomProperty{Name: "doomer:" + name, Value: value}
}

func cbomCount(name string, count int) cbomProperty {
	return cbomProp(name, strconv.Itoa(count))
}

// WriteCBOM records the diff assessment without inferring algorithms from rule IDs.
func WriteCBOM(out io.Writer, result kotsclient.ReleasePQCCheck) error {
	check := result.Check
	if check.Category != "pqc" || check.Scope != "diff" ||
		(check.Complete && check.Assessment != "subq") ||
		(!check.Complete && check.Assessment != "unassessed") {
		return fmt.Errorf("Doomer returned an invalid PQC assessment")
	}
	status := "partial"
	if check.Complete {
		status = "complete"
	}
	properties := []cbomProperty{
		cbomProp("scan:check-id", result.CheckID),
		cbomProp("scan:scope", check.Scope),
		cbomProp("scan:category", check.Category),
		cbomProp("scan:status", status),
		cbomProp("scan:assessment", check.Assessment),
		cbomProp("scan:screening-complete", strconv.FormatBool(check.Complete)),
		cbomCount("scan:screened-files", check.Files),
		cbomProp("source:repository", check.Repository),
		cbomProp("source:commit", check.Commit),
	}
	for _, finding := range check.Findings {
		data, err := json.Marshal(finding)
		if err != nil {
			return fmt.Errorf("encode PQC finding: %w", err)
		}
		properties = append(properties, cbomProp("scan:finding", string(data)))
	}
	bom := pqcCBOM{
		Schema: cbomSchema, Format: "CycloneDX", SpecVersion: "1.6", Version: 1,
		Metadata: cbomMetadata{
			Tools:      cbomTools{Components: []cbomComponent{{Type: "application", Name: "Doomer"}}},
			Properties: properties,
		},
		Components:   []cbomComponent{},
		Compositions: []cbomComposition{{Aggregate: "incomplete"}},
	}
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	return encoder.Encode(bom)
}
