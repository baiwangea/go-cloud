# Cloud Service Container

[English](#english) | [中文](#chinese)

---

## English

Cloud is a containerized SSH service environment that allows remote access and management. It provides a simple way to deploy and manage SSH services in container environments.

### Features

- SSH service based on containerization
- Support for root user login
- Password authentication
- Simplified deployment process

### Technical Architecture

- Language: Go (1.23.0)
- Containerization: Docker
- Dependencies:
  - github.com/BurntSushi/toml v1.4.0
  - golang.org/x/crypto v0.26.0

### Quick Start

1. Build the image:
   ```
   docker build -t cloud .
   ```

2. Run the container:
   ```
   docker run -d -p 2222:22 --name cloud-service cloud
   ```

3. Connect via SSH:
   ```
   ssh root@localhost -p 2222
   ```
   Default password: `root`

### Deployment

Using Docker Compose:
```
docker-compose up -d
```

---

## Chinese

Cloud 是一个基于容器的 SSH 服务环境，允许远程访问和管理。它提供了一种简单的方式来在容器环境中部署和管理 SSH 服务。

### 功能特性

- 基于容器化的 SSH 服务
- 支持 root 用户登录
- 密码认证
- 简化的部署流程

### 技术架构

- 语言: Go (1.23.0)
- 容器化: Docker
- 依赖:
  - github.com/BurntSushi/toml v1.4.0
  - golang.org/x/crypto v0.26.0

### 快速开始

1. 构建镜像:
   ```
   docker build -t cloud .
   ```

2. 运行容器:
   ```
   docker run -d -p 2222:22 --name cloud-service cloud
   ```

3. 通过 SSH 连接:
   ```
   ssh root@localhost -p 2222
   ```
   默认密码: `root`

### 部署

使用 Docker Compose:
```
docker-compose up -d
```