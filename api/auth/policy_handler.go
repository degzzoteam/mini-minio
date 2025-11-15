package auth

import (
	"encoding/json"
	"net/http"
)

// ---------- CREATE POLICY ----------
func CreatePolicyHandler(w http.ResponseWriter, r *http.Request) {
	var policy Policy
	if err := json.NewDecoder(r.Body).Decode(&policy); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	name := r.URL.Query().Get("name")
	if name == "" {
		http.Error(w, "Missing ?name=", http.StatusBadRequest)
		return
	}

	if err := SavePolicy(name, policy); err != nil {
		http.Error(w, "Failed to save policy", http.StatusInternalServerError)
		return
	}

	JsonResponse(w, map[string]interface{}{
		"success": true,
		"policy":  name,
	})
}

// ---------- LIST POLICIES ----------
func ListPoliciesHandler(w http.ResponseWriter, r *http.Request) {
	list, err := ListPolicies()
	if err != nil {
		http.Error(w, "Failed to list policies", http.StatusInternalServerError)
		return
	}
	JsonResponse(w, map[string]interface{}{
		"success":  true,
		"policies": list,
	})
}
