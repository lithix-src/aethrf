package mcp

import (
	"encoding/json"
	"net/http"
	"net/url"
)

// work joins the tools of the contract with their code.
var work = map[string]func(*call) (object, error){
	setDashboardView:                 arrangeDashboard,
	readSurroundings:                 surroundings,
	"aetherrf_read_mesh":             readMesh,
	"aetherrf_get_status":            status,
	"aetherrf_list_profiles":         profiles,
	"aetherrf_estimate_scan":         estimate,
	"aetherrf_read_observations":     observations,
	"aetherrf_read_changes":          changes,
	"aetherrf_read_coverage":         coverage,
	"aetherrf_read_events":           events,
	"aetherrf_read_jobs":             readJobs,
	"aetherrf_read_bands":            bandTable,
	"aetherrf_find_signals":          findSignals,
	"aetherrf_explain_frequency":     explainFrequency,
	"aetherrf_read_spectrum":         readSpectrum,
	"aetherrf_describe_page":         describePage,
	"aetherrf_list_channels":         listChannels,
	"aetherrf_read_refresh":          readRefresh,
	"aetherrf_refresh":               startRefresh,
	"aetherrf_read_signals":          readSignals,
	"aetherrf_read_history":          readHistory,
	"aetherrf_read_processing":       readProcessing,
	"aetherrf_read_library":          readLibrary,
	"aetherrf_read_logs":             readLogs,
	"aetherrf_read_limits":           readLimits,
	"aetherrf_show_visual":           showVisual,
	"aetherrf_check_together":        checkTogether,
	"aetherrf_list_outputs":          listOutputs,
	"aetherrf_read_snapshot":         readSnapshot,
	"aetherrf_read_interpretations":  readInterpretations,
	"aetherrf_add_interpretation":    addInterpretation,
	"aetherrf_submit_scan":           submit,
	"aetherrf_cancel_scan":           cancel,
	"aetherrf_read_settings":         settings,
	"aetherrf_set_duty":              put("/v1/admin/duties", "duty_id", "aetherrf_list_profiles", "See the whole schedule."),
	"aetherrf_remove_duty":           remove("/v1/admin/duties", "duty_id"),
	"aetherrf_save_profile":          put("/v1/admin/profiles", "profile_id", "aetherrf_list_profiles", "See every profile and its duties."),
	"aetherrf_remove_profile":        remove("/v1/admin/profiles", "profile_id"),
	"aetherrf_set_hardware_defaults": hardwareDefaults,
	"aetherrf_accept_receiver":       put("/v1/admin/receiver", "", "aetherrf_get_status", "See whether the receiver works now."),
	"aetherrf_set_page_settings":     put("/v1/admin/ui-settings", "", "aetherrf_read_settings", "Check the settings that are in force."),
	"aetherrf_set_antenna":           put("/v1/admin/antenna", "", "aetherrf_find_signals", "See what is known with this antenna."),
}

// put sends the arguments to the API as they are, except for the ID, which goes in the path.
func put(path, id, tool, why string) func(*call) (object, error) {
	return func(c *call) (object, error) {
		body, err := args[map[string]json.RawMessage](c)
		if err != nil {
			return nil, err
		}
		target := path
		if id != "" {
			var name string
			if err := json.Unmarshal(body[id], &name); err != nil {
				return nil, badArgument("%s: %v", id, err)
			}
			delete(body, id)
			target = in(path, name)
		}
		return c.change(target, body, tool, why)
	}
}

func (c *call) change(path string, body any, tool, why string) (object, error) {
	var now json.RawMessage
	if _, err := c.request(http.MethodPut, path, nil, "", body, &now); err != nil {
		return nil, err
	}
	c.suggest(tool, nil, why)
	return object{"result": now}, nil
}

func remove(path, id string) func(*call) (object, error) {
	return func(c *call) (object, error) {
		a, err := args[map[string]string](c)
		if err != nil {
			return nil, err
		}
		if _, err := c.request(http.MethodDelete, in(path, a[id]), nil, "", nil, nil); err != nil {
			return nil, err
		}
		c.suggest("aetherrf_list_profiles", nil, "See what is left.")
		return object{"result": object{"removed": a[id]}}, nil
	}
}

// hardwareDefaults never turns the amplifier or the bias-tee on, so the tool does not ask.
func hardwareDefaults(c *call) (object, error) {
	body, err := args[object](c)
	if err != nil {
		return nil, err
	}
	body["amp_enabled"], body["bias_tee_enabled"] = false, false
	return c.change("/v1/admin/hardware-defaults", body, "aetherrf_read_settings", "Check the settings that are in force.")
}

func settings(c *call) (object, error) {
	out := object{}
	for name, path := range map[string]string{
		"retention": "/v1/admin/retention", "hardware_defaults": "/v1/admin/hardware-defaults", "configuration": "/v1/admin/configuration",
	} {
		var v json.RawMessage
		if err := c.get(path, nil, &v); err != nil {
			return nil, err
		}
		out[name] = v
	}
	var clients, grants map[string]json.RawMessage
	if err := c.get("/v1/admin/clients", nil, &clients); err != nil {
		return nil, err
	}
	if err := c.get("/v1/admin/grants", url.Values{"limit": {"50"}}, &grants); err != nil {
		return nil, err
	}
	out["clients"], out["grants"] = clients["clients"], grants["grants"]
	return out, nil
}
