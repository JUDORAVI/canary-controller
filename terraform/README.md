# Terraform for Canary Controller

Two self-contained root modules:

- `terraform/ecs` — ECR + CloudWatch + ECS Fargate + ALB, with Container Insights.
- `terraform/eks` — EKS control plane + managed node group on the default VPC.

## ECS

```bash
cd terraform/ecs
terraform init
terraform plan -var="image=ghcr.io/JUDORAVI/canary-controller:latest"
terraform apply
```

## EKS

```bash
cd terraform/eks
terraform init
terraform apply
aws eks update-kubeconfig --region us-east-1 --name canary-controller-dev
kubectl apply -k k8s/
```

> These modules use the default VPC when `vpc_id`/`subnet_ids` are empty.
> No remote backend is configured; add one before team use.
