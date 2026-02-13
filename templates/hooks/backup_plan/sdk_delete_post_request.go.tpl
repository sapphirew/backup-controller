	// Handle ResourceNotFoundException gracefully - if the plan is already deleted,
	// we should treat this as a successful deletion rather than an error
	if err != nil {
		var awsErr smithy.APIError
		if errors.As(err, &awsErr) && awsErr.ErrorCode() == "ResourceNotFoundException" {
			// Plan already deleted, return success
			return nil, nil
		}
	}
