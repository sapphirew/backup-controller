	// Handle ResourceNotFoundException gracefully - if the vault is already deleted,
	// we should treat this as a successful deletion rather than an error
	if err != nil {
		var awsErr smithy.APIError
		if errors.As(err, &awsErr) {
			switch awsErr.ErrorCode() {
			case "ResourceNotFoundException":
				// Vault already deleted, return success
				return nil, nil
			case "InvalidResourceStateException":
				// Vault has recovery points and cannot be deleted
				// Return a terminal error with a clear message
				return nil, ackerr.NewTerminalError(fmt.Errorf("cannot delete backup vault: vault contains recovery points that must be deleted first"))
			}
		}
	}
