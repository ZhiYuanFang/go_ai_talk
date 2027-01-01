package main

import (
	"fmt"
	"os"
	"strings"

	"hello/internal/controller"
	"hello/internal/platform/dbcfg"
	"hello/internal/platform/loggercfg"
	"hello/internal/platform/rediscfg"
	"hello/internal/platform/runtimecheck"
	device "hello/internal/services/device"
	_ "hello/internal/shared/runtime"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/glog"
)

func main() {
	prepareDeviceServiceRuntime()
	ctx := gctx.New()
	// device-service 与其他领域服务保持一致的 fail-fast 启动语义。
	if err := runtimecheck.CheckDependencies(ctx, runtimecheck.DependencyOptions{RequireRabbitMQ: false}); err != nil {
		glog.Fatalf(ctx, "dependency check failed: %v", err)
		return
	}
	// sim-user 退役：幂等清理模拟号行并 DROP wx.is_simulated。
	if err := device.EnsureWxIsSimulatedColumnDropped(ctx); err != nil {
		glog.Fatalf(ctx, "wx is_simulated drop failed: %v", err)
		return
	}
	// usage 运维「型号」列：幂等补齐 wx.device_model（客户端上报原文，可空）。
	if err := device.EnsureWxDeviceModelColumn(ctx); err != nil {
		glog.Fatalf(ctx, "wx device_model schema ensure failed: %v", err)
		return
	}
	if err := device.EnsureEventIsAppointmentColumn(ctx); err != nil {
		glog.Fatalf(ctx, "event is_appointment schema ensure failed: %v", err)
		return
	}
	if err := device.EnsureEventMergePredictColumn(ctx); err != nil {
		glog.Fatalf(ctx, "event merge_predict schema ensure failed: %v", err)
		return
	}
	if err := device.EnsureEventInfluenceEventIdsColumn(ctx); err != nil {
		glog.Fatalf(ctx, "event influence_event_ids schema ensure failed: %v", err)
		return
	}
	if err := device.EnsureAppointmentNextTable(ctx); err != nil {
		glog.Fatalf(ctx, "appointment_next schema ensure failed: %v", err)
		return
	}
	if err := device.EnsureSurveyTables(ctx); err != nil {
		glog.Fatalf(ctx, "survey schema ensure failed: %v", err)
		return
	}
	if err := device.EnsurePredictProIdeaTables(ctx); err != nil {
		glog.Fatalf(ctx, "predict_pro_idea schema ensure failed: %v", err)
		return
	}
	if _, err := device.EnsureSurveySingleCampaign(ctx); err != nil {
		glog.Fatalf(ctx, "survey single campaign ensure failed: %v", err)
		return
	}
	if err := device.EnsureXiaozhiMcpBindingTable(ctx); err != nil {
		glog.Fatalf(ctx, "xiaozhi_mcp_binding schema ensure failed: %v", err)
		return
	}
	if err := device.EnsureXiaozhiMcpSpeakerMacColumn(ctx); err != nil {
		glog.Fatalf(ctx, "xiaozhi_mcp_binding speaker_mac ensure failed: %v", err)
		return
	}
	if err := device.EnsureMerchantConsoleSchema(ctx); err != nil {
		glog.Fatalf(ctx, "merchant console schema ensure failed: %v", err)
		return
	}
	if err := device.EnsureBackfillWxBabyMembers(ctx); err != nil {
		glog.Fatalf(ctx, "wx_baby_member backfill failed: %v", err)
		return
	}
	s := g.Server("device-service")
	applyDeviceServiceAddress(s)
	controller.RegisterDeviceServiceHTTP(s)
	s.Run()
}

func prepareDeviceServiceRuntime() {
	// 默认使用 device-service 专属配置，确保服务边界清晰。
	if strings.TrimSpace(os.Getenv("GF_GCFG_FILE")) == "" {
		_ = os.Setenv("GF_GCFG_FILE", "manifest/config/config.device-service.yaml")
	}
	dbcfg.ApplyGroupFromEnv("device-service", "default", "DEVICE_DB_LINK", "GF_DATABASE_DEFAULT_LINK")
	rediscfg.ApplyDefaultFromEnv("device-service")
	// MUST 在 dbcfg/rediscfg（可能已初始化 logger）之后，用 GF_LOGGER_LEVEL 覆盖 yaml level。
	loggercfg.ApplyFromEnv("device-service")
}

func applyDeviceServiceAddress(s interface{ SetAddr(address string) }) {
	addr := strings.TrimSpace(os.Getenv("DEVICE_SERVICE_ADDR"))
	if addr == "" {
		addr = ":9803"
	}
	if !strings.Contains(addr, ":") {
		addr = fmt.Sprintf(":%s", addr)
	}
	s.SetAddr(addr)
}
