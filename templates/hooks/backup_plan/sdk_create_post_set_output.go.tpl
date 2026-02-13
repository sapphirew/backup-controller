	// Ensure ACKResourceMetadata is properly initialized
	if ko.Status.ACKResourceMetadata == nil {
		ko.Status.ACKResourceMetadata = &ackv1alpha1.ResourceMetadata{}
	}

	// Set the backup plan ARN from the create response
	if resp.BackupPlanArn != nil && ko.Status.ACKResourceMetadata.ARN == nil {
		arn := ackv1alpha1.AWSResourceName(*resp.BackupPlanArn)
		ko.Status.ACKResourceMetadata.ARN = &arn
	}

	// Set the backup plan ID from the create response
	if resp.BackupPlanId != nil {
		ko.Status.BackupPlanID = resp.BackupPlanId
	}

	// Set the version ID from the create response
	if resp.VersionId != nil {
		ko.Status.VersionID = resp.VersionId
	}

	// Set the creation date from the create response
	if resp.CreationDate != nil {
		ko.Status.CreationDate = &metav1.Time{Time: *resp.CreationDate}
	}
