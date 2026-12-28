package gatewayapp

import "testing"

func TestAdminPredictProSSERequiresAdminJWTPath(t *testing.T) {
	if !IsGatewayAdminAPIPath("/device/admin/sse/predict-pro") {
		t.Fatal("Hub Pro SSE must require Admin JWT")
	}
	if IsGatewayAdminAPIPath("/device/app/sse/predict-pro") {
		t.Fatal("App Pro SSE must not be treated as Admin API")
	}
}
