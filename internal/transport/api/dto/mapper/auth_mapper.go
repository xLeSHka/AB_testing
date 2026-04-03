package mapper

import (
	"backend/internal/application/common"
	"backend/internal/transport/api/dto/response"
)

func ToTokenResponse(token *common.TokenResult) response.TokenResponse {
	return response.TokenResponse{
		Token: token.Token,
	}
}
