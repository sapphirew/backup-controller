	// Sync numberOfRecoveryPoints from describe response
	ko.Status.NumberOfRecoveryPoints = &resp.NumberOfRecoveryPoints

	// Sync locked status from describe response
	if resp.Locked != nil {
		ko.Status.Locked = resp.Locked
	}

	// Sync lockDate from describe response
	if resp.LockDate != nil {
		ko.Status.LockDate = &metav1.Time{Time: *resp.LockDate}
	}

	// Sync lock configuration retention days from describe response
	if resp.MinRetentionDays != nil {
		ko.Status.MinRetentionDays = resp.MinRetentionDays
	}
	if resp.MaxRetentionDays != nil {
		ko.Status.MaxRetentionDays = resp.MaxRetentionDays
	}

