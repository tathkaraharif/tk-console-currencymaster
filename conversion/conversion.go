package conversion

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"gitlab.com/tathkarah/tk-backend-sdk/audit"
	common "gitlab.com/tathkarah/tk-backend-sdk/common"
	commonhelpers "gitlab.com/tathkarah/tk-backend-sdk/common/helpers"
	"gitlab.com/tathkarah/tk-backend-sdk/common/tkerrors"
	"gitlab.com/tathkarah/tk-backend-sdk/notify"
	"gitlab.com/tathkarah/tk-backend-sdk/sdk/client"
	"gitlab.com/tathkarah/tk-backend-sdk/sdk/currencyconversion"
	global "gitlab.com/tathkarah/tk-backend-sdk/workflow/wf-functions"
)

const CurrencyConversionIdentifier string = "currency-conversion"

type CurrencyConversionModel struct {
	ID             int       `json:"id,omitempty"`
	MultiplyRate   float64   `json:"multiplyRate,omitempty"`
	DivideRate     float64   `json:"divideRate,omitempty"`
	BufferRate     float64   `json:"bufferRate,omitempty"`
	ValidFrom      time.Time `json:"validFrom,omitempty"`
	ValidTo        time.Time `json:"validTo,omitempty"`
	ToCurrencyID   int       `json:"toCurrencyId,omitempty"`
	FromCurrencyID int       `json:"fromCurrencyId,omitempty"`
	Docstatus      string    `json:"docstatus,omitempty"`
	DocType        string    `json:"doctype,omitempty"`
}

type currencyConversionHandler struct{}

func init() {
	common.CentralHandlerRegistry[CurrencyConversionIdentifier] = NewCurrencyConversionHandler
}

func NewCurrencyConversionHandler() common.ModuleHandler {

	c := new(currencyConversionHandler)

	return c
}

func (h *currencyConversionHandler) Create(c *fiber.Ctx) error {
	hash := c.Query("hash", "")
	ctx, err := commonhelpers.CreateContextWithUsersDetails(c)
	if err != nil {
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkForbiddenError(tkerrors.ErrorFindingUserDetailsFromCtx + err.Error()),
		})
	}

	var details CurrencyConversionModel
	err = c.BodyParser(&details)
	if err != nil {
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkBadRequestError(tkerrors.ErrorInput + err.Error()),
		})
	}

	client := client.GetClient()
	if details.DocType != "" && hash != "" {
		tablename, err := notify.DecryptTableName(hash)
		if err != nil {
			return c.Status(200).JSON(common.NewStandardResponse{
				Success: false,
				Error:   tkerrors.TkBadRequestError(tkerrors.ErrorInput + err.Error()),
			})
		}
		status, err := global.GetStatus(tablename, details.DocType)
		if err != nil {
			return c.Status(200).JSON(common.NewStandardResponse{
				Success: false,
				Error:   tkerrors.TkBadRequestError(tkerrors.ErrorInput + err.Error()),
			})
		}
		details.Docstatus = status
	}
	if err := client.CurrencyConversion.Create().
		SetMultiplyRate(details.MultiplyRate).
		SetDivideRate(details.DivideRate).
		SetNillableBufferRate(&details.BufferRate).
		SetValidFrom(details.ValidFrom).
		SetNillableValidTo(&details.ValidTo).
		SetToCurrencyID(int32(details.ToCurrencyID)).
		SetFromCurrencyID(int32(details.FromCurrencyID)).
		SetNillableDoctype(&details.DocType).
		SetNillableDocstatus(&details.Docstatus).
		Exec(ctx); err != nil {
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkInternalError(tkerrors.ErrorPerformingOperation + err.Error()),
		})
	}

	return c.Status(200).JSON(common.NewStandardResponse{
		Success: true,
	})
}

func (h *currencyConversionHandler) Update(c *fiber.Ctx) error {
	hash := c.Query("hash", "")
	ctx, err := commonhelpers.CreateContextWithUsersDetails(c)
	if err != nil {
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkForbiddenError(tkerrors.ErrorFindingUserDetailsFromCtx + err.Error()),
		})
	}

	id, err := strconv.Atoi(c.Query("id", ""))
	if err != nil {
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkBadRequestError(tkerrors.ErrorFindingID + err.Error()),
		})
	}

	var details CurrencyConversionModel
	err = c.BodyParser(&details)
	if err != nil {
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkBadRequestError(tkerrors.ErrorInput + err.Error()),
		})
	}

	client := client.GetClient()
	if details.DocType != "" && hash != "" {
		tablename, err := notify.DecryptTableName(hash)
		if err != nil {
			return c.Status(200).JSON(common.NewStandardResponse{
				Success: false,
				Error:   tkerrors.TkBadRequestError(tkerrors.ErrorInput + err.Error()),
			})
		}
		status, err := global.GetStatus(tablename, details.DocType)
		if err != nil {
			return c.Status(200).JSON(common.NewStandardResponse{
				Success: false,
				Error:   tkerrors.TkBadRequestError(tkerrors.ErrorInput + err.Error()),
			})
		}
		details.Docstatus = status
	}
	if err := client.CurrencyConversion.UpdateOneID(int32(id)).
		SetMultiplyRate(details.MultiplyRate).
		SetDivideRate(details.DivideRate).
		SetNillableBufferRate(&details.BufferRate).
		SetValidFrom(details.ValidFrom).
		SetNillableValidTo(&details.ValidTo).
		SetToCurrencyID(int32(details.ToCurrencyID)).
		SetFromCurrencyID(int32(details.FromCurrencyID)).
		SetNillableDoctype(&details.DocType).
		SetNillableDocstatus(&details.Docstatus).
		Exec(ctx); err != nil {
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkInternalError(tkerrors.ErrorPerformingOperation + err.Error()),
		})
	}

	return c.Status(200).JSON(common.NewStandardResponse{
		Success: true,
	})
}
func (h *currencyConversionHandler) Read(c *fiber.Ctx) error {

	identifier := c.Params("identifier", "")
	if identifier == "" {
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkBadRequestError(tkerrors.ErrorFindingIdentifier),
		})
	}

	id, err := strconv.Atoi(c.Query("id", ""))
	if err != nil {
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkBadRequestError(tkerrors.ErrorFindingID + err.Error()),
		})
	}

	client := client.GetClient()

	data, err := client.CurrencyConversion.Query().
		Where(currencyconversion.ID(int32(id))).Only(c.Context())

	if err != nil {
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkInternalError(tkerrors.ErrorPerformingOperation + err.Error()),
		})
	}

	encryptedTableName, err := global.EncryptTableName("currency_conversion")
	if err != nil {
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkBadRequestError(tkerrors.ErrorInput + err.Error()),
		})
	}
	//find Auditlogs from db
	auditlogs, err := audit.GetLogs(identifier, int(data.ID))
	if err != nil {
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkInternalError(tkerrors.ErrorPerformingOperation + err.Error()),
		})
	}

	return c.Status(200).JSON(common.NewStandardResponse{
		Success: true,
		Results: common.ResultModel{
			Data: struct {
				Data any    `json:"data"`
				Hash string `json:"hash"`
			}{
				Data: data,
				Hash: encryptedTableName,
			},
			Limit: 0,
			Count: 100,
			Audit: common.Audit{
				Log:      auditlogs,
				Comments: "include comment objects here",
			},
		},
	})
}

func (h *currencyConversionHandler) List(c *fiber.Ctx) error {

	switch c.Params("listID", "") {
	case "":
		return h.listAllData(c)
	default:
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkBadRequestError(tkerrors.ErrorFindingIdentifier),
		})
	}
}

func (h *currencyConversionHandler) Delete(c *fiber.Ctx) error {

	ctx, err := commonhelpers.CreateContextWithUsersDetails(c)
	if err != nil {
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkForbiddenError(tkerrors.ErrorFindingUserDetailsFromCtx + err.Error()),
		})
	}

	id, err := strconv.Atoi(c.Query("id", ""))
	if err != nil {
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkBadRequestError(tkerrors.ErrorFindingID + err.Error()),
		})
	}

	client := client.GetClient()

	if err := client.CurrencyConversion.UpdateOneID(int32(id)).
		SetIsActive(false).
		Exec(ctx); err != nil {
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkInternalError(tkerrors.ErrorPerformingOperation + err.Error()),
		})
	}

	return c.Status(200).JSON(common.NewStandardResponse{
		Success: true,
	})
}
