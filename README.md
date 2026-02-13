# ACK Service Controller for AWS Backup

This repository contains source code for the AWS Controllers for Kubernetes (ACK) service controller for AWS Backup.

AWS Backup is a fully managed backup service that centralizes and automates data protection across AWS services. This controller enables Kubernetes users to manage AWS Backup resources as native Kubernetes custom resources.

Please [log issues][ack-issues] and feedback on the main AWS Controllers for Kubernetes Github project.

[ack-issues]: https://github.com/aws-controllers-k8s/community/issues

## Supported Resources

| Resource | Description |
|----------|-------------|
| `BackupVault` | Logical containers for storing recovery points with encryption, access policies, lock configuration, and notifications |
| `BackupPlan` | Backup policies defining schedules, retention, and copy actions |
| `BackupSelection` | Resource assignments linking backup plans to AWS resources including DynamoDB tables |

## Prerequisites

- Kubernetes cluster (EKS recommended)
- AWS credentials configured (IRSA recommended for EKS)
- Helm 3.x (for Helm installation)
- kubectl configured to access your cluster

## Installation

### Using Helm

```bash
# Add the ACK Helm repository
helm repo add ack https://aws-controllers-k8s.github.io/community/helm

# Install the controller
helm install ack-backup-controller ack/backup-controller \
  --namespace ack-system \
  --create-namespace \
  --set aws.region=us-west-2
```

### Using IRSA (IAM Roles for Service Accounts)

For EKS clusters, configure IRSA for secure AWS authentication:

```bash
# Create IAM role and service account
eksctl create iamserviceaccount \
  --name ack-backup-controller \
  --namespace ack-system \
  --cluster your-cluster-name \
  --attach-policy-arn arn:aws:iam::aws:policy/AWSBackupFullAccess \
  --approve

# Install with service account annotation
helm install ack-backup-controller ack/backup-controller \
  --namespace ack-system \
  --set aws.region=us-west-2 \
  --set serviceAccount.annotations."eks\.amazonaws\.com/role-arn"=arn:aws:iam::ACCOUNT_ID:role/ack-backup-controller
```

## Quick Start

### 1. Create a Backup Vault

```yaml
apiVersion: backup.services.k8s.aws/v1alpha1
kind: BackupVault
metadata:
  name: my-backup-vault
spec:
  backupVaultName: my-backup-vault
  backupVaultTags:
    Environment: production
```

### 2. Create a Backup Plan

```yaml
apiVersion: backup.services.k8s.aws/v1alpha1
kind: BackupPlan
metadata:
  name: daily-backup-plan
spec:
  backupPlan:
    backupPlanName: daily-backup
    rules:
      - ruleName: daily-rule
        targetBackupVaultName: my-backup-vault
        scheduleExpression: "cron(0 5 ? * * *)"
        startWindowMinutes: 60
        completionWindowMinutes: 180
        lifecycle:
          deleteAfterDays: 30
```

### 3. Create a Backup Selection

```yaml
apiVersion: backup.services.k8s.aws/v1alpha1
kind: BackupSelection
metadata:
  name: dynamodb-selection
spec:
  backupPlanRef:
    from:
      name: daily-backup-plan
  backupSelection:
    selectionName: dynamodb-tables
    iamRoleARN: arn:aws:iam::ACCOUNT_ID:role/AWSBackupDefaultServiceRole
    resources:
      - "arn:aws:dynamodb:us-west-2:ACCOUNT_ID:table/my-table"
```

## Required IAM Permissions

The controller requires IAM permissions to manage AWS Backup resources. Below are the minimum required permissions:

### Controller IAM Policy

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": [
        "backup:CreateBackupVault",
        "backup:DeleteBackupVault",
        "backup:DescribeBackupVault",
        "backup:ListBackupVaults",
        "backup:PutBackupVaultAccessPolicy",
        "backup:GetBackupVaultAccessPolicy",
        "backup:DeleteBackupVaultAccessPolicy",
        "backup:PutBackupVaultLockConfiguration",
        "backup:PutBackupVaultNotifications",
        "backup:GetBackupVaultNotifications",
        "backup:DeleteBackupVaultNotifications",
        "backup:CreateBackupPlan",
        "backup:DeleteBackupPlan",
        "backup:GetBackupPlan",
        "backup:UpdateBackupPlan",
        "backup:ListBackupPlans",
        "backup:CreateBackupSelection",
        "backup:DeleteBackupSelection",
        "backup:GetBackupSelection",
        "backup:ListBackupSelections",
        "backup:TagResource",
        "backup:UntagResource",
        "backup:ListTags"
      ],
      "Resource": "*"
    }
  ]
}
```

### Backup Service Role

BackupSelection resources require an IAM role that AWS Backup assumes to perform backup operations. Create a service role with the following trust policy:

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

Attach the `AWSBackupServiceRolePolicyForBackup` and `AWSBackupServiceRolePolicyForRestores` managed policies to this role.

## Examples

See the [examples](./examples/) directory for complete example manifests:

- [BackupVault Examples](./examples/backup-vault/)
- [BackupPlan Examples](./examples/backup-plan/)
- [BackupSelection Examples](./examples/backup-selection/)
- [DynamoDB Backup Examples](./examples/dynamodb-backup/)

## Resource Reference

### BackupVault

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `spec.backupVaultName` | string | Yes | Name of the backup vault (immutable) |
| `spec.encryptionKeyARN` | string | No | KMS key ARN for encryption (immutable) |
| `spec.backupVaultTags` | map[string]string | No | Tags for the vault |

Status fields:
- `status.ackResourceMetadata.arn` - The ARN of the backup vault
- `status.numberOfRecoveryPoints` - Number of recovery points in the vault
- `status.locked` - Whether the vault is locked
- `status.lockDate` - Date when the vault lock becomes immutable

### BackupPlan

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `spec.backupPlan.backupPlanName` | string | Yes | Name of the backup plan |
| `spec.backupPlan.rules` | []RuleInput | Yes | List of backup rules |
| `spec.backupPlanTags` | map[string]string | No | Tags for the plan |

Rule fields:
- `ruleName` - Name of the rule (required)
- `targetBackupVaultName` - Target vault name
- `scheduleExpression` - Cron expression for schedule
- `startWindowMinutes` - Start window in minutes
- `completionWindowMinutes` - Completion window in minutes
- `lifecycle.deleteAfterDays` - Days before deletion
- `lifecycle.moveToColdStorageAfterDays` - Days before cold storage transition
- `copyActions` - Cross-region/account copy configurations
- `enableContinuousBackup` - Enable point-in-time recovery

Status fields:
- `status.backupPlanID` - The ID of the backup plan
- `status.versionID` - Current version of the plan
- `status.ackResourceMetadata.arn` - The ARN of the backup plan

### BackupSelection

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `spec.backupPlanID` | string | Yes* | Backup plan ID (immutable) |
| `spec.backupPlanRef` | reference | Yes* | Reference to BackupPlan resource |
| `spec.backupSelection.selectionName` | string | Yes | Name of the selection |
| `spec.backupSelection.iamRoleARN` | string | Yes | IAM role for backup operations |
| `spec.backupSelection.resources` | []string | No | List of resource ARNs |
| `spec.backupSelection.listOfTags` | []Condition | No | Tag-based selection |
| `spec.backupSelection.conditions` | Conditions | No | Advanced selection conditions |
| `spec.backupSelection.notResources` | []string | No | Resources to exclude |

*Either `backupPlanID` or `backupPlanRef` is required.

Status fields:
- `status.selectionID` - The ID of the backup selection
- `status.creationDate` - When the selection was created

## Cross-Resource References

The controller supports Kubernetes-native resource references:

```yaml
# Reference a BackupPlan by name
spec:
  backupPlanRef:
    from:
      name: my-backup-plan
      namespace: default  # optional, defaults to same namespace
```

## Conditions

The controller sets standard ACK conditions on resources:

| Condition | Description |
|-----------|-------------|
| `ACK.ResourceSynced` | True when the resource is synced with AWS |
| `ACK.Terminal` | True when a terminal error occurred |
| `ACK.ReferencesResolved` | True when all references are resolved |

## Troubleshooting

### Common Issues

1. **ResourceNotFoundException during deletion**: The controller handles this gracefully - deletion completes successfully.

2. **InvalidParameterValueException**: Check that all ARNs and names are valid. This is a terminal error.

3. **AccessDeniedException**: Verify the controller has the required IAM permissions.

4. **Vault with recovery points**: BackupVaults containing recovery points cannot be deleted. Remove recovery points first.

### Viewing Controller Logs

```bash
kubectl logs -n ack-system deployment/ack-backup-controller -f
```

### Checking Resource Status

```bash
kubectl describe backupvault my-vault
kubectl describe backupplan my-plan
kubectl describe backupselection my-selection
```

## Contributing

We welcome community contributions and pull requests.

See our [contribution guide](/CONTRIBUTING.md) for more information on how to report issues, set up a development environment, and submit code.

We adhere to the [Amazon Open Source Code of Conduct][coc].

You can also learn more about our [Governance](/GOVERNANCE.md) structure.

[coc]: https://aws.github.io/code-of-conduct

## License

This project is [licensed](/LICENSE) under the Apache-2.0 License.
