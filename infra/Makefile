# ================================
# Makefile for Semantra Infra
# ================================
# Usage: make <target>
# Run 'make help' to see all available targets

.PHONY: help \
        init network env up down restart logs \
        registry-init registry-install registry-up registry-down registry-logs \
        git-up git-down git-logs \
        forgejo-setup forgejo-template forgejo-init \
        k3d-create k3d-delete k3d-info \
        argocd-install argocd-portforward argocd-admin-password argocd-open

# ------------------------
# Config
# ------------------------

NETWORK_NAME=git-net
SUBNET=172.30.0.0/16
GATEWAY=172.30.0.1

ENV_FILE=.env
ENV_INTERNAL_FILE=.env.internal
ENV_FILES=--env-file $(ENV_FILE) --env-file $(ENV_INTERNAL_FILE)

REGISTRY_DIR=./registry
GIT_DIR=./git

# ArgoCD
ARGOCD_NAMESPACE=argocd
ARGOCD_SERVICE=argocd-server
ARGOCD_PORT=18082
ARGOCD_HOST=localhost

# ------------------------
# Help
# ------------------------

help:
	@echo "Available commands:"
	@echo ""
	@awk 'BEGIN {FS = ":.*?#"} /^[a-zA-Z0-9_-]+:.*?#/ {printf "  %-25s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# ------------------------
# Shared
# ------------------------

init:   ## Remove all docker volumes and networks
	@echo "Removing all docker volumes and networks..."
	-docker volume rm $$(docker volume ls -q) || true
	docker network prune -f

network:   ## Create Docker network
	@echo "Creating Docker network"
	-docker network rm $(NETWORK_NAME) || true
	docker network create --driver bridge --subnet $(SUBNET) --gateway $(GATEWAY) $(NETWORK_NAME)

env:   ## Write .env.internal with HOST_EXTERNAL_IP
	@echo "Writing .env.internal with HOST_EXTERNAL_IP"
	@echo "HOST_INTERNAL_IP=$(GATEWAY)" > $(ENV_INTERNAL_FILE)
	@echo "HOST_EXTERNAL_IP=$$(ifconfig en0 | grep 'inet ' | awk '{print $$2}')" >> $(ENV_INTERNAL_FILE)

up: network env registry-up git-up k3d-create ## Start Registry, Git, and k3d

down: ## Stop all services
	@echo "Stopping all services"
	$(MAKE) registry-down
	$(MAKE) git-down
	$(MAKE) k3d-delete

restart: down env up ## Restart all services

logs: ## Tail logs for all services
	docker compose -f $(REGISTRY_DIR)/docker-compose.yml logs -f &
	docker compose -f $(GIT_DIR)/docker-compose.yml logs -f

# ------------------------
# Registry / Harbor
# ------------------------

registry-init: ## Render harbor.yml with envsubst
	@echo "Rendering harbor.yml"
	docker run --rm \
		$(ENV_FILES) \
		-v $(CURDIR)/$(REGISTRY_DIR):/workdir \
		alpine \
		sh -c "apk add --no-cache gettext && envsubst < /workdir/harbor.yml.tmpl > /workdir/harbor.yml"

registry-install: ## Install Harbor
	cd $(REGISTRY_DIR) && ./install.sh

registry-up: ## Start Harbor registry
	docker compose $(ENV_FILES) -f $(REGISTRY_DIR)/docker-compose.yml up -d

registry-down: ## Stop Harbor registry
	docker compose -f $(REGISTRY_DIR)/docker-compose.yml down

registry-logs: ## Tail Harbor logs
	docker compose -f $(REGISTRY_DIR)/docker-compose.yml logs -f

# ------------------------
# Git / Forgejo
# ------------------------

git-up: ## Start Forgejo (Git) service
	docker compose $(ENV_FILES) -f $(GIT_DIR)/docker-compose.yml up -d

git-down: ## Stop Forgejo (Git) service
	docker compose -f $(GIT_DIR)/docker-compose.yml down

git-logs: ## Tail Forgejo logs
	docker compose -f $(GIT_DIR)/docker-compose.yml logs -f

forgejo-setup: ## Run interactive Forgejo setup
	docker run --rm -it \
		-p 3000:3000 \
		-p 222:22 \
		-v $(CURDIR)/git/data/forgejo:/data \
		codeberg.org/forgejo/forgejo:11.0.0

forgejo-template: ## Copy Forgejo app.ini template
	mkdir -p ./git/data/forgejo/gitea/conf
	cp ./git/conf/forgejo/app.ini.template ./git/data/forgejo/gitea/conf/app.ini.template

forgejo-init: ## Render Forgejo config with envsubst
	docker run --rm \
		$(ENV_FILES) \
		-v $(CURDIR)/git/data/forgejo:/data \
		alpine \
		sh -c "apk add --no-cache gettext && envsubst < /data/gitea/conf/app.ini.template > /data/gitea/conf/app.ini"

# ------------------------
# K3d / ArgoCD
# ------------------------

k3d-create: ## Create k3d cluster
	k3d cluster create gitops-lab --config ./k3d-cluster.yaml

k3d-delete: ## Delete k3d cluster
	k3d cluster delete gitops-lab

k3d-info: ## Show cluster info
	kubectl cluster-info --context k3d-gitops-lab

argocd-install: ## Install ArgoCD into k3d cluster
	kubectl create namespace $(ARGOCD_NAMESPACE) --dry-run=client -o yaml | kubectl apply -f -
	kubectl apply -n $(ARGOCD_NAMESPACE) -f https://raw.githubusercontent.com/argoproj/argo-cd/stable/manifests/install.yaml

argocd-portforward: ## Port-forward ArgoCD UI
	@echo "Port-forwarding ArgoCD UI on :$(ARGOCD_PORT)"
	@if lsof -i :$(ARGOCD_PORT); then \
	  echo "Port $(ARGOCD_PORT) is already in use. Kill the process or run make argocd-portforward-stop."; \
	else \
	  echo "Get admin password: make argocd-admin-password"; \
	  kubectl port-forward svc/$(ARGOCD_SERVICE) -n $(ARGOCD_NAMESPACE) $(ARGOCD_PORT):443 --address 0.0.0.0 || true; \
	fi

argocd-admin-password: ## Get initial ArgoCD admin password
	@echo "Initial ArgoCD admin password:"
	@kubectl -n $(ARGOCD_NAMESPACE) get secret argocd-initial-admin-secret -o jsonpath="{.data.password}" | base64 -d; echo

argocd-open: ## Open ArgoCD UI in browser
	xdg-open https://$(ARGOCD_HOST):$(ARGOCD_PORT) || open https://$(ARGOCD_HOST):$(ARGOCD_PORT) || true

