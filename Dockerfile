FROM ubuntu:20.04

# 设置环境变量，避免任何交互式提示
ENV DEBIAN_FRONTEND=noninteractive

# 更新系统并安装SSH服务
RUN apt-get update && apt-get install -y openssh-server && apt-get install -y openssh-client && apt-get install -y vim

# 设置 root 用户的密码为 root（请根据需要修改）
RUN echo 'root:root' | chpasswd

# 允许 root 用户通过 SSH 登录
RUN sed -i 's/#PermitRootLogin prohibit-password/PermitRootLogin yes/' /etc/ssh/sshd_config

# 启用密码认证（默认是关闭的）
RUN sed -i 's/#PasswordAuthentication yes/PasswordAuthentication yes/' /etc/ssh/sshd_config

# 暴露端口 22
EXPOSE 22

# 启动 SSH 守护进程并保持容器运行
CMD ["/usr/sbin/sshd", "-D"]