package handler

import (
	"io"

	"github.com/jpunique/clare-vogue/backend/pkg/garments/model"
)

type createGarmentBody struct {
	Description      *string `json:"description"`
	Instructions     *string `json:"instructions"`
	MaterialSource   *string `json:"materialSource"`
	MaterialNotes    *string `json:"materialNotes"`
	AgreedPrice      *string `json:"agreedPrice"`
	DueDate          *string `json:"dueDate"`
	MeasurementSetID *string `json:"measurementSetId"`
	NextAction       *string `json:"nextAction"`
}

func parseCreateGarment(body io.Reader) (*model.CreateGarmentRequest, error) {
	var b createGarmentBody
	if err := decodeBody(body, &b); err != nil {
		return nil, err
	}
	var v validator
	v.text("description", b.Description, true, 300)
	r := &model.CreateGarmentRequest{
		Description:      deref(b.Description),
		Instructions:     v.text("instructions", b.Instructions, false, 5000),
		MaterialSource:   v.oneOf("materialSource", b.MaterialSource, false, materialSources),
		MaterialNotes:    v.text("materialNotes", b.MaterialNotes, false, 5000),
		AgreedPrice:      v.price("agreedPrice", b.AgreedPrice, false),
		DueDate:          v.isoDate("dueDate", b.DueDate),
		MeasurementSetID: v.uuid("measurementSetId", b.MeasurementSetID),
		NextAction:       v.text("nextAction", b.NextAction, false, 500),
	}
	return r, v.err()
}

func parsePrice(body io.Reader) (*model.PriceRequest, error) {
	var b struct {
		AgreedPrice *string `json:"agreedPrice"`
		Reason      *string `json:"reason"`
	}
	if err := decodeBody(body, &b); err != nil {
		return nil, err
	}
	var v validator
	v.price("agreedPrice", b.AgreedPrice, true)
	v.text("reason", b.Reason, true, 1000)
	return &model.PriceRequest{AgreedPrice: deref(b.AgreedPrice), Reason: deref(b.Reason)}, v.err()
}

func parseReason(body io.Reader) (*model.ReasonRequest, error) {
	var b struct {
		Reason *string `json:"reason"`
	}
	if err := decodeBody(body, &b); err != nil {
		return nil, err
	}
	var v validator
	v.text("reason", b.Reason, true, 1000)
	return &model.ReasonRequest{Reason: deref(b.Reason)}, v.err()
}

func parseProgress(body io.Reader) (*model.ProgressRequest, error) {
	var b struct {
		Stage        *string `json:"stage"`
		Note         *string `json:"note"`
		NextAction   *string `json:"nextAction"`
		ReworkReason *string `json:"reworkReason"`
	}
	if err := decodeBody(body, &b); err != nil {
		return nil, err
	}
	var v validator
	v.oneOf("stage", b.Stage, true, allStages)
	r := &model.ProgressRequest{
		Stage:        deref(b.Stage),
		Note:         v.text("note", b.Note, false, 5000),
		NextAction:   v.text("nextAction", b.NextAction, false, 500),
		ReworkReason: v.text("reworkReason", b.ReworkReason, false, 1000),
	}
	return r, v.err()
}

func parseFitting(body io.Reader) (*model.FittingRequest, error) {
	var b struct {
		Outcome              *string `json:"outcome"`
		RequestedAlterations *string `json:"requestedAlterations"`
		Notes                *string `json:"notes"`
		CompletedAt          *string `json:"completedAt"`
	}
	if err := decodeBody(body, &b); err != nil {
		return nil, err
	}
	var v validator
	v.oneOf("outcome", b.Outcome, true, fittingOutcomes)
	r := &model.FittingRequest{
		Outcome:              deref(b.Outcome),
		RequestedAlterations: v.text("requestedAlterations", b.RequestedAlterations, false, 5000),
		Notes:                v.text("notes", b.Notes, false, 5000),
		CompletedAt:          v.isoDate("completedAt", b.CompletedAt),
	}
	return r, v.err()
}

func parseDelivery(body io.Reader) (*model.DeliveryRequest, error) {
	var b struct {
		Method           *string `json:"method"`
		RecipientName    *string `json:"recipientName"`
		Notes            *string `json:"notes"`
		OccurredAt       *string `json:"occurredAt"`
		AgreementTerms   *string `json:"agreementTerms"`
		AgreedFollowUpAt *string `json:"agreedFollowUpAt"`
	}
	if err := decodeBody(body, &b); err != nil {
		return nil, err
	}
	var v validator
	v.oneOf("method", b.Method, true, deliveryMethods)
	r := &model.DeliveryRequest{
		Method:           deref(b.Method),
		RecipientName:    v.text("recipientName", b.RecipientName, false, 200),
		Notes:            v.text("notes", b.Notes, false, 5000),
		OccurredAt:       v.isoDate("occurredAt", b.OccurredAt),
		AgreementTerms:   v.text("agreementTerms", b.AgreementTerms, false, 5000),
		AgreedFollowUpAt: v.isoDate("agreedFollowUpAt", b.AgreedFollowUpAt),
	}
	return r, v.err()
}

func parseSettlement(body io.Reader) (*model.SettlementRequest, error) {
	var b struct {
		AmountToRefund    *string `json:"amountToRefund"`
		AmountRetained    *string `json:"amountRetained"`
		Reason            *string `json:"reason"`
		CustomerAgreement *string `json:"customerAgreement"`
	}
	if err := decodeBody(body, &b); err != nil {
		return nil, err
	}
	var v validator
	v.price("amountToRefund", b.AmountToRefund, true)
	v.price("amountRetained", b.AmountRetained, true)
	v.text("reason", b.Reason, true, 1000)
	v.text("customerAgreement", b.CustomerAgreement, true, 5000)
	return &model.SettlementRequest{
		AmountToRefund:    deref(b.AmountToRefund),
		AmountRetained:    deref(b.AmountRetained),
		Reason:            deref(b.Reason),
		CustomerAgreement: deref(b.CustomerAgreement),
	}, v.err()
}

func parseRefund(body io.Reader) (*model.RefundRequest, error) {
	var b struct {
		Amount     *string `json:"amount"`
		Method     *string `json:"method"`
		RefundedAt *string `json:"refundedAt"`
		Reference  *string `json:"reference"`
		Note       *string `json:"note"`
	}
	if err := decodeBody(body, &b); err != nil {
		return nil, err
	}
	var v validator
	v.price("amount", b.Amount, true)
	v.oneOf("method", b.Method, true, paymentMethods)
	r := &model.RefundRequest{
		Amount:     deref(b.Amount),
		Method:     deref(b.Method),
		RefundedAt: v.isoDate("refundedAt", b.RefundedAt),
		Reference:  v.text("reference", b.Reference, false, 200),
		Note:       v.text("note", b.Note, false, 5000),
	}
	return r, v.err()
}
