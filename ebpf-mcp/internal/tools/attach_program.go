// internal/tools/attach_program.go
package tools

import (
	"fmt"

	"github.com/sameehj/ebpf-mcp/internal/ebpf"
	"github.com/sameehj/ebpf-mcp/pkg/types"
)

func AttachProgramTool(input map[string]interface{}) (interface{}, error) {
	// Add debug logging
	fmt.Printf("[DEBUG] AttachProgram input: %+v\n", input)

	// Handle nil or empty input
	if input == nil {
		return &ebpf.AttachProgramResult{
			Success:     false,
			ToolVersion: "v1",
			Message:     "input is nil",
		}, fmt.Errorf("input is nil")
	}

	// Safe parsing with nil checks
	args, err := parseAttachProgramInputSafely(input)
	if err != nil {
		return &ebpf.AttachProgramResult{
			Success:     false,
			ToolVersion: "v1",
			Message:     fmt.Sprintf("parsing error: %v", err),
		}, err
	}

	// Call the actual eBPF attachment function
	return ebpf.AttachProgram(args)
}

func parseAttachProgramInputSafely(input map[string]interface{}) (*ebpf.AttachProgramArgs, error) {
	var args ebpf.AttachProgramArgs

	// Parse program_id
	if programIDRaw, exists := input["program_id"]; exists && programIDRaw != nil {
		if programID, ok := programIDRaw.(float64); ok {
			args.ProgramID = int(programID)
		} else {
			return nil, fmt.Errorf("program_id must be a number")
		}
	} else {
		return nil, fmt.Errorf("program_id is required")
	}

	// Prefer structured attachment (docs/schema.json style) if present.
	// Fallback to legacy flat fields: attach_type/target/pin_path/options.
	if attachmentRaw, exists := input["attachment"]; exists && attachmentRaw != nil {
		attachment, ok := attachmentRaw.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("attachment must be an object")
		}

		typRaw, ok := attachment["type"]
		if !ok || typRaw == nil {
			return nil, fmt.Errorf("attachment.type is required")
		}
		typ, ok := typRaw.(string)
		if !ok {
			return nil, fmt.Errorf("attachment.type must be a string")
		}

		paramsRaw, ok := attachment["params"]
		if !ok || paramsRaw == nil {
			return nil, fmt.Errorf("attachment.params is required")
		}
		params, ok := paramsRaw.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("attachment.params must be an object")
		}

		switch typ {
		case "kprobe":
			// function (required), retprobe (optional), offset (ignored by current implementation)
			fnRaw, ok := params["function"]
			if !ok || fnRaw == nil {
				return nil, fmt.Errorf("attachment.params.function is required for kprobe")
			}
			fn, ok := fnRaw.(string)
			if !ok || fn == "" {
				return nil, fmt.Errorf("attachment.params.function must be a non-empty string")
			}
			args.Target = fn

			// If retprobe=true, map to legacy attach_type=kretprobe
			if retprobeRaw, ok := params["retprobe"]; ok && retprobeRaw != nil {
				if retprobe, ok := retprobeRaw.(bool); ok && retprobe {
					args.AttachType = "kretprobe"
				}
			}
			if args.AttachType == "" {
				args.AttachType = "kprobe"
			}

			if pinRaw, ok := params["link_pin_path"]; ok && pinRaw != nil {
				if pin, ok := pinRaw.(string); ok {
					args.PinPath = pin
				}
			}
		case "tracepoint":
			grpRaw, ok := params["group"]
			if !ok || grpRaw == nil {
				return nil, fmt.Errorf("attachment.params.group is required for tracepoint")
			}
			grp, ok := grpRaw.(string)
			if !ok || grp == "" {
				return nil, fmt.Errorf("attachment.params.group must be a non-empty string")
			}
			nameRaw, ok := params["name"]
			if !ok || nameRaw == nil {
				return nil, fmt.Errorf("attachment.params.name is required for tracepoint")
			}
			name, ok := nameRaw.(string)
			if !ok || name == "" {
				return nil, fmt.Errorf("attachment.params.name must be a non-empty string")
			}
			args.AttachType = "tracepoint"
			// Legacy expects a single string; use "group:name"
			args.Target = fmt.Sprintf("%s:%s", grp, name)

			if pinRaw, ok := params["link_pin_path"]; ok && pinRaw != nil {
				if pin, ok := pinRaw.(string); ok {
					args.PinPath = pin
				}
			}
		case "xdp":
			ifaceRaw, ok := params["interface"]
			if !ok || ifaceRaw == nil {
				return nil, fmt.Errorf("attachment.params.interface is required for xdp")
			}
			iface, ok := ifaceRaw.(string)
			if !ok || iface == "" {
				return nil, fmt.Errorf("attachment.params.interface must be a non-empty string")
			}
			args.AttachType = "xdp"
			args.Target = iface

			if modeRaw, ok := params["mode"]; ok && modeRaw != nil {
				if mode, ok := modeRaw.(string); ok && mode != "" {
					if args.Options == nil {
						args.Options = map[string]interface{}{}
					}
					args.Options["mode"] = mode
				}
			}
			if pinRaw, ok := params["link_pin_path"]; ok && pinRaw != nil {
				if pin, ok := pinRaw.(string); ok {
					args.PinPath = pin
				}
			}
		default:
			return nil, fmt.Errorf("unsupported attachment.type: %s", typ)
		}
	} else {
		// Parse attach_type (legacy)
		if attachTypeRaw, exists := input["attach_type"]; exists && attachTypeRaw != nil {
			if attachType, ok := attachTypeRaw.(string); ok {
				args.AttachType = attachType
			} else {
				return nil, fmt.Errorf("attach_type must be a string")
			}
		} else {
			return nil, fmt.Errorf("attach_type is required (or provide attachment)")
		}

		// Parse target (optional for some attach types)
		if targetRaw, exists := input["target"]; exists && targetRaw != nil {
			if target, ok := targetRaw.(string); ok {
				args.Target = target
			}
		}

		// Parse pin_path (optional)
		if pinPathRaw, exists := input["pin_path"]; exists && pinPathRaw != nil {
			if pinPath, ok := pinPathRaw.(string); ok {
				args.PinPath = pinPath
			}
		}

		// Parse options (optional)
		if optionsRaw, exists := input["options"]; exists && optionsRaw != nil {
			if options, ok := optionsRaw.(map[string]interface{}); ok {
				args.Options = options
			}
		}
	}

	return &args, nil
}

func init() {
	RegisterTool(types.Tool{
		ID:          "attach_program",
		Title:       "Attach eBPF Program",
		Description: "Attaches a loaded eBPF program to a kernel hook point.",
		InputSchema: map[string]interface{}{
			"type":     "object",
			"required": []string{"program_id"},
			"properties": map[string]interface{}{
				"program_id": map[string]interface{}{
					"type":        "integer",
					"description": "ID of the loaded eBPF program",
				},
				"attachment": map[string]interface{}{
					"type":        "object",
					"description": "Structured attachment input (preferred). If provided, legacy attach_type/target fields are optional.",
				},
				"attach_type": map[string]interface{}{
					"type":        "string",
					"enum":        []string{"xdp", "kprobe", "kretprobe", "tracepoint", "cgroup"},
					"description": "Type of attachment point",
				},
				"target": map[string]interface{}{
					"type":        "string",
					"description": "Target interface, function, or cgroup path",
				},
				"pin_path": map[string]interface{}{
					"type":        "string",
					"description": "Path to pin the link object",
				},
				"options": map[string]interface{}{
					"type":        "object",
					"description": "Additional attachment options",
					"properties": map[string]interface{}{
						"flags": map[string]interface{}{
							"type": "integer",
						},
						"priority": map[string]interface{}{
							"type": "integer",
						},
					},
				},
			},
			"oneOf": []map[string]interface{}{
				{"required": []string{"attachment"}},
				{"required": []string{"attach_type"}},
			},
		},
		OutputSchema: map[string]interface{}{
			"type":     "object",
			"required": []string{"success", "tool_version"},
			"properties": map[string]interface{}{
				"success":      map[string]interface{}{"type": "boolean"},
				"tool_version": map[string]interface{}{"type": "string"},
				"link_id":      map[string]interface{}{"type": "integer"},
				"pin_path":     map[string]interface{}{"type": "string"},
				"message":      map[string]interface{}{"type": "string"},
				"error": map[string]interface{}{
					"$ref": "https://ebpf-mcp.dev/schemas/error.schema.json#/definitions/Error",
				},
			},
		},
		Annotations: map[string]interface{}{
			"title":          "Attach Program",
			"idempotentHint": false,
			"readOnlyHint":   false,
		},
		Call: AttachProgramTool,
	})
}
