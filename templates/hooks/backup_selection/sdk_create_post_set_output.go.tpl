	// Ensure ACKResourceMetadata is properly initialized
	if ko.Status.ACKResourceMetadata == nil {
		ko.Status.ACKResourceMetadata = &ackv1alpha1.ResourceMetadata{}
	}

	// Set the selection ID from the create response
	if resp.SelectionId != nil {
		ko.Status.SelectionID = resp.SelectionId
	}

	// Set the creation date from the create response
	if resp.CreationDate != nil {
		ko.Status.CreationDate = &metav1.Time{Time: *resp.CreationDate}
	}
