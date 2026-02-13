	// Sync versionID from get response
	if resp.VersionId != nil {
		ko.Status.VersionID = resp.VersionId
	}

	// Sync creationDate from get response
	if resp.CreationDate != nil {
		ko.Status.CreationDate = &metav1.Time{Time: *resp.CreationDate}
	}

	// Sync backup plan ARN from get response
	if resp.BackupPlanArn != nil {
		if ko.Status.ACKResourceMetadata == nil {
			ko.Status.ACKResourceMetadata = &ackv1alpha1.ResourceMetadata{}
		}
		arn := ackv1alpha1.AWSResourceName(*resp.BackupPlanArn)
		ko.Status.ACKResourceMetadata.ARN = &arn
	}
