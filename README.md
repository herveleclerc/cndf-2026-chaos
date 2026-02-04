
# CNDF 2026 - Chaos Engineering Game

This repository contains the source code and configuration for the "Chaos Engineering Game" presented at CNDF 2026. This interactive game demonstrates the principles of chaos engineering by injecting faults into a live microservices application running on Kubernetes.

## Overview

The project is an interactive, gamified demonstration of chaos engineering. The audience participates by voting on how to resolve production incidents simulated in a microservices application. A Go-based **Game Controller** interprets the votes and uses **Chaos Mesh** to inject failures into the system, revealing the consequences of each decision in real-time.

The core application is the **Boutique Shop**, a modified version of the Google Cloud Microservices Demo, deployed on a Kubernetes cluster. Monitoring is handled by **Prometheus** and **Grafana**, providing live feedback on the application's health.

## Features

- **Interactive Chaos Scenarios**: Three levels of chaos experiments (latency, split-brain, and node failure).
- **Audience Participation**: A voting system allows the audience to decide how to respond to each incident.
- **Real-time Monitoring**: Live dashboards in Grafana show the impact of chaos experiments on the application.
- **Go-based Game Controller**: A custom controller that manages the game state and triggers chaos experiments via the Chaos Mesh API.
- **Kubernetes-Native**: The entire application and its components are deployed on Kubernetes.

## Architecture

The project consists of the following components:

- **Game Controller**: A Go application that serves an admin UI and an API to control the game. It executes `kubectl` commands to apply Chaos Mesh YAML files.
- **Admin UI**: A simple HTML/JS frontend for the presenter to manage the game flow.
- **Boutique Shop**: The target microservices application where chaos is injected.
- **Chaos Mesh**: The chaos engineering platform used to inject faults into the Kubernetes cluster.
- **Prometheus & Grafana**: For collecting metrics and visualizing the application's state.
- **Kubernetes Cluster**: The underlying infrastructure for all components.

## Prerequisites

- A Kubernetes cluster
- `kubectl` configured to connect to your cluster
- Docker and Docker Buildx
- A domain name and Cloudflare API token (for ingress)

## Getting Started

### 1. Label Kubernetes Nodes

The application requires specific node labels to schedule pods correctly.

```bash
kubectl label node <node-1-name> role=admin
kubectl label node <node-2-name> role=shop
kubectl label node <node-3-name> role=shop
```

### 2. Deploy the Application

The Kubernetes manifests in the `k8s/` directory describe all the necessary components. Deploy them using `kubectl`.

```bash
# Deploy the boutique application
kubectl apply -f k8s/boutique/boutique.yaml

# Deploy the game controller
kubectl apply -f ks/game-controller/k8s-game-controller.yaml

# Deploy Chaos Mesh, Prometheus, and other components as needed.
```

### 3. Build and Push Docker Images

The `build.sh` script builds and pushes the Docker images for the admin UI and the game controller.

```bash
./build.sh
```

## How to Play

The game is controlled via a series of `curl` commands, as detailed in the `run.md` file. The presenter follows the runbook to trigger different levels and scenarios based on audience votes.

### Example Workflow

1. **Start a Level**:
   ```bash
   curl "https://my.chaos.leclerc.biz/api/admin/level?set=1"
   ```

2. **Inject a Fault**:
   ```bash
   curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=l1_init"
   ```

3. **Apply the Audience's "Fix"**:
   Based on the vote, run the corresponding command. For example, if the audience votes for option 'A':
   ```bash
   curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=l1_scale_fail"
   ```

4. **Heal the System**:
   After each scenario, return the system to a stable state.
   ```bash
   curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=heal"
   ```

## Monitoring

Dashboards are available in Grafana to monitor the application's health. The JSON definitions for these dashboards are in the `k8s/game-controller/` directory.

## Scenario Scripts

The `scenario/` directory contains shell scripts that automate the `curl` commands for each step of the game. These can be used for testing or running through the demonstration.

---

This project was created for the CNDF 2026 conference. For more details, refer to the `presentation.md` file.
