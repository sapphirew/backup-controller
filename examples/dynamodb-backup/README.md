# DynamoDB Backup Examples

This directory contains complete examples for backing up DynamoDB tables using AWS Backup.

## Overview

AWS Backup provides centralized backup management for DynamoDB tables, including:
- Scheduled backups with customizable retention
- Point-in-time recovery (PITR) via continuous backup
- Cross-region and cross-account copy for disaster recovery
- Tag-based resource selection

## Complete Setup

The `complete-dynamodb-backup.yaml` file contains all resources needed to set up DynamoDB backups:

1. **BackupVault** - Storage for recovery points
2. **BackupPlan** - Backup schedule and retention policy
3. **BackupSelection** - DynamoDB table selection

## Usage

### Prerequisites

1. Create an IAM role for AWS Backup:

```bash
# Create the trust policy
cat > trust-policy.json << 'EOF'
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
EOF

# Create the role
aws iam create-role \
  --role-name AWSBackupDefaultServiceRole \
  --assume-role-policy-document file://trust-policy.json

# Attach managed policies
aws iam attach-role-policy \
  --role-name AWSBackupDefaultServiceRole \
  --policy-arn arn:aws:iam::aws:policy/service-role/AWSBackupServiceRolePolicyForBackup

aws iam attach-role-policy \
  --role-name AWSBackupDefaultServiceRole \
  --policy-arn arn:aws:iam::aws:policy/service-role/AWSBackupServiceRolePolicyForRestores
```

2. Tag your DynamoDB tables for backup:

```bash
aws dynamodb tag-resource \
  --resource-arn arn:aws:dynamodb:us-west-2:123456789012:table/my-table \
  --tags Key=backup,Value=true Key=Environment,Value=production
```

### Deploy the Backup Configuration

```bash
# Edit the manifest to update account IDs and region
vim complete-dynamodb-backup.yaml

# Apply all resources
kubectl apply -f complete-dynamodb-backup.yaml

# Verify resources are created
kubectl get backupvault,backupplan,backupselection

# Check detailed status
kubectl describe backupselection dynamodb-backup-selection
```

## Examples

| File | Description |
|------|-------------|
| `complete-dynamodb-backup.yaml` | Complete setup with vault, plan, and selection |
| `dynamodb-pitr.yaml` | Point-in-time recovery configuration |
| `dynamodb-cross-region.yaml` | Cross-region backup for disaster recovery |

## DynamoDB-Specific Considerations

### Supported Features

- Full table backups
- Point-in-time recovery (continuous backup)
- Cross-region copy
- Cross-account copy

### Resource ARN Format

DynamoDB table ARN format:
```
arn:aws:dynamodb:{region}:{account-id}:table/{table-name}
```

### Tag-Based Selection

To back up all DynamoDB tables with a specific tag:

```yaml
backupSelection:
  selectionName: tagged-dynamodb
  iamRoleARN: arn:aws:iam::123456789012:role/AWSBackupDefaultServiceRole
  listOfTags:
    - conditionType: STRINGEQUALS
      conditionKey: backup
      conditionValue: "true"
```

### Continuous Backup (PITR)

Enable continuous backup for point-in-time recovery:

```yaml
rules:
  - ruleName: continuous-rule
    enableContinuousBackup: true
    lifecycle:
      deleteAfterDays: 35
```

Note: Continuous backup retention is limited to 35 days maximum.

## Monitoring

### Check Backup Status

```bash
# List recovery points in the vault
aws backup list-recovery-points-by-backup-vault \
  --backup-vault-name dynamodb-backup-vault

# Check backup job status
aws backup list-backup-jobs \
  --by-resource-type DynamoDB
```

### Kubernetes Status

```bash
# Check if resources are synced
kubectl get backupvault,backupplan,backupselection -o wide

# View conditions
kubectl get backupselection dynamodb-backup-selection -o jsonpath='{.status.conditions}'
```

## Troubleshooting

### Common Issues

1. **AccessDeniedException**: Ensure the IAM role has the required permissions
2. **ResourceNotFoundException**: Verify the DynamoDB table exists and the ARN is correct
3. **InvalidParameterValueException**: Check that all ARNs are properly formatted

### Verify IAM Role

```bash
# Check role exists
aws iam get-role --role-name AWSBackupDefaultServiceRole

# Verify attached policies
aws iam list-attached-role-policies --role-name AWSBackupDefaultServiceRole
```
