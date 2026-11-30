/**
 * @Author Awen
 * @Date 2025/04/04
 * @Email wengaolng@gmail.com
 **/

package logic

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/wenlng/go-captcha-service/internal/cache"
	"github.com/wenlng/go-captcha-service/internal/common"
	"github.com/wenlng/go-captcha-service/internal/config"
	"github.com/wenlng/go-captcha-service/internal/pkg/gocaptcha"
	"go.uber.org/zap"
)

// CommonLogic .
type CommonLogic struct {
	svcCtx *common.SvcContext

	cacheMgr   *cache.CacheManager
	dynamicCfg *config.DynamicConfig
	logger     *zap.Logger
	captcha    *gocaptcha.GoCaptcha
}

// NewCommonLogic .
func NewCommonLogic(svcCtx *common.SvcContext) *CommonLogic {
	return &CommonLogic{
		svcCtx:     svcCtx,
		cacheMgr:   svcCtx.CacheMgr,
		dynamicCfg: svcCtx.DynamicConfig,
		logger:     svcCtx.Logger,
		captcha:    svcCtx.Captcha,
	}
}

// unknownClient is stored when binding is enabled but the client IP cannot be
// determined. It never equals a resolved IP, so such an entry can never be
// answered (fail closed).
const unknownClient = "unknown"

// bindClient records the requesting client's IP on a new captcha entry when
// bind_captcha_to_client_ip is enabled.
func bindClient(ctx context.Context, cfg config.Config, captData *cache.CaptCacheData) {
	if !cfg.BindCaptchaToClientIP {
		return
	}
	captData.Client = common.ClientIPFromContext(ctx)
	if captData.Client == "" {
		captData.Client = unknownClient
	}
}

// clientMatches reports whether the current request comes from the client
// the captcha was issued to. Entries issued without binding always match;
// a bound entry never matches a request whose client IP is unknown.
func clientMatches(ctx context.Context, captData *cache.CaptCacheData) bool {
	if captData.Client == "" {
		return true
	}
	ip := common.ClientIPFromContext(ctx)
	return ip != "" && ip != unknownClient && captData.Client == ip
}

// CheckStatus .
func (cl *CommonLogic) CheckStatus(ctx context.Context, key string) (ret bool, err error) {
	if key == "" {
		return false, fmt.Errorf("invalid key")
	}

	cacheData, err := cl.cacheMgr.GetCache().GetCache(ctx, key)
	if err != nil {
		return false, fmt.Errorf("failed to get cache: %v", err)
	}

	if cacheData == "" {
		return false, nil
	}

	var captData *cache.CaptCacheData
	err = json.Unmarshal([]byte(cacheData), &captData)
	if err != nil {
		return false, fmt.Errorf("failed to json unmarshal: %v", err)
	}

	return captData.Status == 1, nil
}

// GetStatusInfo .
func (cl *CommonLogic) GetStatusInfo(ctx context.Context, key string) (data *cache.CaptCacheData, err error) {
	if key == "" {
		return nil, fmt.Errorf("invalid key")
	}

	captData := &cache.CaptCacheData{}

	cacheData, err := cl.cacheMgr.GetCache().GetCache(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("failed to get cache: %v", err)
	}

	if cacheData == "" {
		captData.Data = struct{}{}
		return captData, nil
	}

	err = json.Unmarshal([]byte(cacheData), &captData)
	if err != nil {
		return nil, fmt.Errorf("failed to json unmarshal: %v", err)
	}

	return captData, nil
}

// DelStatusInfo .
func (cl *CommonLogic) DelStatusInfo(ctx context.Context, key string) (ret bool, err error) {
	if key == "" {
		return false, fmt.Errorf("invalid key")
	}

	err = cl.cacheMgr.GetCache().DeleteCache(ctx, key)
	if err != nil {
		return false, fmt.Errorf("failed to delete cache: %v", err)
	}

	return true, nil
}
