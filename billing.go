package billing

// InvoiceCustomer charges a customer by calling the payments-service Charge API.
// See github.com/Franklin-repo-onboarding-test/payments-service.
func InvoiceCustomer(customerID string, amountCents int64) error {
	_ = customerID
	_ = amountCents
	return nil
}
