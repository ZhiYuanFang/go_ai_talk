package v1

import "github.com/gogf/gf/v2/frame/g"

// ---------- App 用户域：画像（扁平路径 /device/app/api/user/*） ----------

// DeviceProfileGetReq 查询设备画像（内部服务调用）。
type DeviceProfileGetReq struct {
	g.Meta   `path:"/device/app/api/user/get" method:"get" tags:"device" summary:"查询设备画像"`
	DeviceNo string `json:"deviceNo" p:"deviceNo" dc:"设备号"`
}

// DeviceProfileGetRes 设备画像响应。
type DeviceProfileGetRes struct {
	DeviceNo string `json:"deviceNo"`
	BabyName string `json:"babyName" dc:"宝宝名字"`
	Birthday int64  `json:"birthday" dc:"生日，Unix 秒"`
	Sex      int    `json:"sex"`
}

// DeviceProfileSaveReq 保存设备画像（内部/网关可调）。
type DeviceProfileSaveReq struct {
	g.Meta   `path:"/device/app/api/user/save" method:"post" tags:"device" summary:"保存设备画像"`
	DeviceNo string `json:"deviceNo" dc:"设备号"`
	BabyName string `json:"babyName" dc:"宝宝名字"`
	Birthday int64  `json:"birthday" dc:"生日，Unix 秒"`
	Sex      int    `json:"sex" dc:"性别"`
}

// DeviceProfileSaveRes 保存成功。
type DeviceProfileSaveRes struct{}

// DeviceProfileBindPreviewReq 绑定前只读预览宝宝昵称（不写绑定关系）。
type DeviceProfileBindPreviewReq struct {
	g.Meta   `path:"/device/app/api/user/bind_preview" method:"post" tags:"device" summary:"绑定前预览宝宝昵称"`
	DeviceNo string `json:"deviceNo" dc:"设备号"`
}

// DeviceProfileBindPreviewRes 预览结果（最小字段）。
type DeviceProfileBindPreviewRes struct {
	DeviceNo string `json:"deviceNo" dc:"回显设备号"`
	BabyName string `json:"babyName" dc:"宝宝昵称，可空"`
}

// DeviceProfileBindWxReq 绑定设备到当前 wx（wx 主键来自 Header X-Internal-Wx-Id，由 gateway-app 从 JWT sub 注入）。
type DeviceProfileBindWxReq struct {
	g.Meta   `path:"/device/app/api/user/bindwx" method:"post" tags:"device" summary:"wx 绑定设备"`
	DeviceNo string `json:"deviceNo" dc:"设备号"`
}

// DeviceProfileBindWxRes 绑定成功。
type DeviceProfileBindWxRes struct{}

// DeviceProfileAutoSaveReq 自动保存画像（wx 主键来自 Header X-Internal-Wx-Id）。
type DeviceProfileAutoSaveReq struct {
	g.Meta   `path:"/device/app/api/user/auto_save" method:"post" tags:"device" summary:"自动保存画像并返回设备号"`
	BabyName string `json:"babyName" dc:"宝宝名字"`
	Birthday int64  `json:"birthday" dc:"生日，Unix 秒"`
	Sex      int    `json:"sex"      dc:"性别"`
}

// DeviceProfileAutoSaveRes 返回设备号。
type DeviceProfileAutoSaveRes struct {
	DeviceNo string `json:"deviceNo"`
}

// ---------- App 用户域：微信（与网关聚合 POST /device/app/api/login 区分） ----------

// DeviceWxLoginReq 微信登录（仅业务，不返回 JWT）。
type DeviceWxLoginReq struct {
	g.Meta   `path:"/device/app/api/user/login" method:"post" tags:"device" summary:"微信登录业务"`
	JsCode   string `json:"jsCode"   dc:"微信开放平台授权临时 code（移动应用 SendAuth 或网站 qrconnect），服务端 OAuth 换 unionid"`
	Platform string `json:"platform" dc:"与 wechat.platforms 配置键一致，如 ios/android/web"`
}

// DeviceWxLoginRes 微信登录业务响应。
type DeviceWxLoginRes struct {
	WxId      int64  `json:"wxId"`
	DeviceNo  string `json:"deviceNo"`
	IsNewUser bool   `json:"isNewUser"`
}

// DeviceAppleLoginReq Apple 登录（仅业务，不返回 JWT）。
type DeviceAppleLoginReq struct {
	g.Meta            `path:"/device/app/api/user/apple/login" method:"post" tags:"device" summary:"Apple 登录业务"`
	IdentityToken     string `json:"identityToken" dc:"Apple Sign in with Apple 返回的 identityToken（JWT）"`
	Platform          string `json:"platform" dc:"客户端平台，如 ios"`
	AuthorizationCode string `json:"authorizationCode,omitempty" dc:"可选；本变更不强制服务端换票"`
}

// DeviceAppleLoginRes Apple 登录业务响应。
type DeviceAppleLoginRes struct {
	WxId      int64  `json:"wxId"`
	DeviceNo  string `json:"deviceNo"`
	IsNewUser bool   `json:"isNewUser"`
}

// DeviceAppleBindReq 将 Apple 身份绑定到当前 wx 行（Header X-Internal-Wx-Id）。
type DeviceAppleBindReq struct {
	g.Meta        `path:"/device/app/api/user/apple/bind" method:"post" tags:"device" summary:"绑定 Apple 到当前账号"`
	IdentityToken string `json:"identityToken" dc:"Apple identityToken（JWT）"`
	Platform      string `json:"platform" dc:"客户端平台，如 ios"`
}

// DeviceAppleBindRes 绑定 Apple 成功。
type DeviceAppleBindRes struct{}

// DeviceWxBindWxReq 将微信身份绑定到当前 wx 行（不限于用户名账号）。
type DeviceWxBindWxReq struct {
	g.Meta   `path:"/device/app/api/user/wx/bindwx" method:"post" tags:"device" summary:"绑定微信到当前账号"`
	JsCode   string `json:"jsCode" dc:"微信开放平台授权临时 code"`
	Platform string `json:"platform" dc:"平台标识（ios/android/web）"`
}

// DeviceWxBindWxRes 绑定微信成功。
type DeviceWxBindWxRes struct{}

// DeviceUsernameRegisterReq 用户名注册（仅业务，不返回 JWT）。
type DeviceUsernameRegisterReq struct {
	g.Meta   `path:"/device/app/api/user/username/register" method:"post" tags:"device" summary:"用户名注册业务"`
	Account  string `json:"account" dc:"账号"`
	Password string `json:"password" dc:"密码明文（服务端哈希入库）"`
}

// DeviceUsernameRegisterRes 用户名注册业务响应。
type DeviceUsernameRegisterRes struct {
	WxId int64 `json:"wxId"`
}

// DeviceUsernameLoginReq 用户名密码登录（仅业务，不返回 JWT）。
type DeviceUsernameLoginReq struct {
	g.Meta   `path:"/device/app/api/user/username/login" method:"post" tags:"device" summary:"用户名登录业务"`
	Account  string `json:"account" dc:"账号"`
	Password string `json:"password" dc:"密码明文"`
}

// DeviceUsernameLoginRes 用户名密码登录业务响应。
type DeviceUsernameLoginRes struct {
	WxId      int64  `json:"wxId"`
	DeviceNo  string `json:"deviceNo"`
	IsNewUser bool   `json:"isNewUser"`
}

// DeviceUsernameBindWxReq 用户名账号绑定微信（当前账号来自 Header X-Internal-Wx-Id）。
type DeviceUsernameBindWxReq struct {
	g.Meta   `path:"/device/app/api/user/username/bindwx" method:"post" tags:"device" summary:"用户名账号绑定微信"`
	JsCode   string `json:"jsCode" dc:"微信开放平台授权临时 code"`
	Platform string `json:"platform" dc:"平台标识（ios/android/web）"`
}

// DeviceUsernameBindWxRes 绑定微信成功。
type DeviceUsernameBindWxRes struct{}

// DeviceUsernameBindDeviceReq 用户名账号绑定设备号（当前账号来自 Header X-Internal-Wx-Id）。
type DeviceUsernameBindDeviceReq struct {
	g.Meta   `path:"/device/app/api/user/username/bind_device" method:"post" tags:"device" summary:"用户名账号绑定设备号"`
	DeviceNo string `json:"deviceNo" dc:"设备号"`
}

// DeviceUsernameBindDeviceRes 绑定设备成功。
type DeviceUsernameBindDeviceRes struct{}

// DeviceUsernameChangePasswordReq 修改用户名账号密码（当前账号来自 Header X-Internal-Wx-Id）。
type DeviceUsernameChangePasswordReq struct {
	g.Meta      `path:"/device/app/api/user/username/change_password" method:"post" tags:"device" summary:"用户名账号修改密码"`
	OldPassword string `json:"oldPassword" dc:"旧密码"`
	NewPassword string `json:"newPassword" dc:"新密码"`
}

// DeviceUsernameChangePasswordRes 修改密码成功。
type DeviceUsernameChangePasswordRes struct{}

// DeviceWxCreateUsernameReq 微信账号下创建用户名密码（当前账号来自 Header X-Internal-Wx-Id）。
type DeviceWxCreateUsernameReq struct {
	g.Meta   `path:"/device/app/api/user/wx/create_username" method:"post" tags:"device" summary:"微信账号创建用户名密码"`
	Account  string `json:"account" dc:"账号"`
	Password string `json:"password" dc:"密码明文（服务端哈希入库）"`
}

// DeviceWxCreateUsernameRes 微信账号创建用户名成功。
type DeviceWxCreateUsernameRes struct{}

// DeviceWxDeviceLoginReq 设备号业务登录（仅校验设备域已注册，不签发 JWT）。
type DeviceWxDeviceLoginReq struct {
	g.Meta   `path:"/device/app/api/user/device_login" method:"post" tags:"device" summary:"设备号登录业务"`
	DeviceNo string `json:"deviceNo" dc:"设备号，须已在设备域 user 表注册"`
}

// DeviceWxDeviceLoginRes 设备号登录业务响应（无 token）。wxId 为 0 表示当前无 wx 行绑定该设备号；非 0 为 wx 表主键。
type DeviceWxDeviceLoginRes struct {
	WxId      int64  `json:"wxId" dc:"wx 表主键，无绑定时为 0"`
	DeviceNo  string `json:"deviceNo"`
	IsNewUser bool   `json:"isNewUser" dc:"设备号登录恒为 false"`
}

// DeviceUserProfileReq 查询当前账号 profile（wx 主键来自 Header X-Internal-Wx-Id，由 gateway-app 从 JWT sub 注入）。
type DeviceUserProfileReq struct {
	g.Meta `path:"/device/app/api/user/profile" method:"get" tags:"device" summary:"查询当前账号 profile"`
}

// DeviceUserProfileRes 当前账号 profile（不含 unionid/password）。
type DeviceUserProfileRes struct {
	IsWxBound     bool     `json:"isWxBound" dc:"是否已绑定微信（unionid 非空）"`
	IsAppleBound  bool     `json:"isAppleBound" dc:"是否已绑定 Apple（apple_sub 非空）"`
	AuthProviders []string `json:"authProviders" dc:"已配置身份提供方，如 apple/wechat/username"`
	Account       string   `json:"account,omitempty" dc:"用户名账号，未设置时省略"`
	DeviceNo      string   `json:"deviceNo" dc:"已绑定设备号，未绑定时为空字符串"`
}

// DeviceUserDeviceModelPutReq 上报/覆盖当前账号设备型号展示文案（wx 主键来自 Header X-Internal-Wx-Id）。
// 业务：客户端原文入库，服务端不做枚举；空串表示清空；最长 128。
type DeviceUserDeviceModelPutReq struct {
	g.Meta      `path:"/device/app/api/user/device-model" method:"put" tags:"device" summary:"上报设备型号"`
	DeviceModel string `json:"deviceModel" dc:"设备型号展示文案，可空；最长 128；勿含控制字符"`
}

// DeviceUserDeviceModelPutRes 上报成功（空 data）。
type DeviceUserDeviceModelPutRes struct{}

// DeviceWxDetailReq 按 wx 查询已绑定设备号（wx 主键来自 Header X-Internal-Wx-Id）。
type DeviceWxDetailReq struct {
	g.Meta `path:"/device/app/api/user/detail" method:"get" tags:"device" summary:"wx 绑定设备号"`
}

// DeviceWxDetailRes wx 详情。
type DeviceWxDetailRes struct {
	DeviceNo string `json:"deviceNo"`
}

// DeviceUserDeactivateReq 注销账号（按 Header X-Internal-Wx-Id 删除 wx 记录）。
// 注意：该接口仅删除 wx 表当前主键记录，不联动删除其他域数据。
type DeviceUserDeactivateReq struct {
	g.Meta `path:"/device/app/api/user/deactivate" method:"post" tags:"device" summary:"注销账号（删除 wx 记录）"`
}

// DeviceUserDeactivateRes 注销成功。
type DeviceUserDeactivateRes struct{}

// DeviceWxInternalByIDReq 网关内部：按 wx 主键取 unionid。
type DeviceWxInternalByIDReq struct {
	g.Meta `path:"/device/app/api/user/internal/by-id" method:"get" tags:"device" summary:"内部按 id 取 unionid"`
	Id     int64 `json:"id" p:"id" dc:"wx 表主键"`
}

// DeviceWxInternalByIDRes 内部查询响应。
type DeviceWxInternalByIDRes struct {
	UnionId string `json:"unionId"`
}

// DeviceWxInternalWxIDByDeviceNoReq 网关内部：按 device_no 反查 wx 主键。
type DeviceWxInternalWxIDByDeviceNoReq struct {
	g.Meta   `path:"/device/app/api/user/internal/wx-id-by-device-no" method:"get" tags:"device" summary:"内部按 deviceNo 查 wxId"`
	DeviceNo string `json:"deviceNo" p:"deviceNo" dc:"设备号"`
}

// DeviceWxInternalWxIDByDeviceNoRes 内部 wxId 响应。
type DeviceWxInternalWxIDByDeviceNoRes struct {
	WxId int64 `json:"wxId"`
}

// DeviceWxInternalListWxIDsByDeviceNoReq 内部：按 device_no 列出全部绑定 wx 主键。
type DeviceWxInternalListWxIDsByDeviceNoReq struct {
	g.Meta   `path:"/device/app/api/user/internal/wx-ids-by-device-no" method:"get" tags:"device" summary:"内部按 deviceNo 列全部 wxId"`
	DeviceNo string `json:"deviceNo" p:"deviceNo" dc:"设备号"`
}

// DeviceWxInternalListWxIDsByDeviceNoRes 内部 wxId 列表（可能截断）。
type DeviceWxInternalListWxIDsByDeviceNoRes struct {
	WxIds     []int64 `json:"wxIds"`
	Truncated bool    `json:"truncated" dc:"是否因上限截断"`
}

// DeviceWxInternalBabyWxAccountsByDeviceNoReq 内部：按成员关系列出宝宝对应 wx 与账号。
// 不改变 wx-ids-by-device-no 的焦点扇出语义。
type DeviceWxInternalBabyWxAccountsByDeviceNoReq struct {
	g.Meta   `path:"/device/app/api/user/internal/baby-wx-accounts-by-device-no" method:"get" tags:"device" summary:"内部按宝宝列对应 wx 与账号"`
	DeviceNo string `json:"deviceNo" p:"deviceNo" dc:"设备号"`
}

// DeviceWxInternalBabyWxAccountItem 内部账号行。
type DeviceWxInternalBabyWxAccountItem struct {
	WxId    int64  `json:"wxId"`
	Account string `json:"account"`
}

// DeviceWxInternalBabyWxAccountsByDeviceNoRes 内部对应账号列表（可能截断）。
type DeviceWxInternalBabyWxAccountsByDeviceNoRes struct {
	Items     []DeviceWxInternalBabyWxAccountItem `json:"items"`
	Truncated bool                                `json:"truncated" dc:"是否因上限截断"`
}

// DeviceWxInternalDeviceNoByWxIDReq 网关内部：按 wx 主键取 device_no（刷新 access 写 claim 等）。
type DeviceWxInternalDeviceNoByWxIDReq struct {
	g.Meta `path:"/device/app/api/user/internal/device-no-by-wx-id" method:"get" tags:"device" summary:"内部按 wxId 取 device_no"`
	WxId   int64 `json:"wxId" p:"wxId" dc:"wx 表主键"`
}

// DeviceWxInternalDeviceNoByWxIDRes 内部 device_no 响应。
type DeviceWxInternalDeviceNoByWxIDRes struct {
	DeviceNo string `json:"deviceNo"`
}
