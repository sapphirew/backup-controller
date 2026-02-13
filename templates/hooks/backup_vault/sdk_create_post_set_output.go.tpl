	// The vault ARN is already set by the generated code from resp.BackupVaultArn.
	// This hook ensures the ACKResourceMetadata is properly initialized and the ARN is set.
	if ko.Status.ACKResourceMetadata == nil {
		ko.Status.ACKResourceMetadata = &ackv1alpha1.ResourceMetadata{}
	}
	if resp.BackupVaultArn != nil && ko.Status.ACKResourceMetadata.ARN == nil {
		arn := ackv1alpha1.AWSResourceName(*resp.BackupVaultArn)
		ko.Status.ACKResourceMetadata.ARN = &arn
	}

