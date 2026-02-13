# BackupSelection Examples

This directory contains example BackupSelection manifests.

## Examples

| File | Description |
|------|-------------|
| `resource-arns.yaml` | Select specific resources by ARN |
| `tag-based.yaml` | Select resources by tag conditions |
| `advanced-conditions.yaml` | Advanced selection with multiple conditions |
| `with-plan-id.yaml` | Direct plan ID reference |

## Usage

```bash
# Create prerequisites first
kubectl apply -f ../backup-vault/basic-vault.yaml
kubectl apply -f ../backup-plan/daily-backup-plan.yaml

# Wait for the backup plan to be ready
kubectl wait --for=condition=ACK.ResourceSynced backupplan/daily-backup-plan

# Create a backup selection
kubectl apply -f resource-arns.yaml

# Check status
kubectl get backupselection specific-resources-selection

# View details including selection ID
kubectl describe backupselection specific-resources-selection
```

## IAM Role Requirements

The `iamRoleARN` must be a role that AWS Backup can assume. Create a role with:

1. Trust policy allowing `backup.amazonaws.com` to assume the role
2. Permissions to back up the target resources

Example trust policy:
```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": {
        "Service": "backup.amazonaws.com"
      },
      "Action": "sts:AssumeRole"
    }
  ]
}
```

Attach these managed policies:
- `AWSBackupServiceRolePolicyForBackup`
- `AWSBackupServiceRolePolicyForRestores`

## Selection Methods

### By Resource ARNs
```yaml
resources:
  - "arn:aws:dynamodb:us-west-2:123456789012:table/my-table"
```

### By Tags (listOfTags)
```yaml
listOfTags:
  - conditionType: STRINGEQUALS
    conditionKey: backup
    conditionValue: "true"
```

### By Advanced Conditions
```yaml
conditions:
  stringEquals:
    - conditionKey: "aws:ResourceTag/Environment"
      conditionValue: "production"
```

## Condition Types

- `STRINGEQUALS` - Exact match
- `STRINGLIKE` - Wildcard match (use `*` for wildcards)
- `STRINGNOTEQUALS` - Exclude exact match
- `STRINGNOTLIKE` - Exclude wildcard match

## Notes

- BackupSelection is immutable after creation (no update API)
- Either `backupPlanID` or `backupPlanRef` is required
- The IAM role must have permissions for all selected resources
