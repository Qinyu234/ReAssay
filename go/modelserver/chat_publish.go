package modelserver

func (s *Server) publish(req ChatRequest, digest string, response *ChatResponse, deltas []string, pending *flight) {
	receipt := &Receipt{
		SessionID: req.sessionID, ID: req.ID, Digest: digest,
		Response: *response, Deltas: deltas, At: s.now().UnixMilli(),
	}
	if err := s.saveReceipt(receipt); err != nil {
		response.Warning = deliveryRisk + ": " + err.Error()
	}
	s.flights.finish(receiptKey(req.sessionID, req.ID), pending, receipt, nil)
}
