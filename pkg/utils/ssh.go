package utils

import (
	"bytes"
	"fmt"
	"golang.org/x/crypto/ssh"
	"io/ioutil"
	"log"
)

func PrivateLoginSSH(servers []string) {
	// 读取SSH私钥
	privateKey, err := ioutil.ReadFile("/Users/cluo/.ssh/id_rsa")
	if err != nil {
		log.Fatalf("unable to read private key: %v", err)
	}

	// 创建SSH签名
	signer, err := ssh.ParsePrivateKey(privateKey)
	if err != nil {
		log.Fatalf("unable to parse private key: %v", err)
	}

	// 创建SSH客户端配置
	config := &ssh.ClientConfig{
		User: "root",
		Auth: []ssh.AuthMethod{
			ssh.PublicKeys(signer),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), // 假设我们信任所有的主机
	}

	// 批量连接服务器并执行命令
	for _, server := range servers {
		conn, err := ssh.Dial("tcp", server, config)
		if err != nil {
			log.Fatalf("unable to connect to %s: %v", server, err)
		}
		defer conn.Close()

		// 创建新的会话
		session, err := conn.NewSession()
		if err != nil {
			log.Fatalf("unable to create session: %v", err)
		}
		defer session.Close()

		// 执行命令
		output, err := session.CombinedOutput("ls -al")
		if err != nil {
			log.Fatalf("unable to execute command: %v", err)
		}

		fmt.Printf("Server %s Output:\n%s\n", server, output)
	}
}

type ServerConfig struct {
	Name     string `yaml:"name"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Host     string `yaml:"host"`
}

func PwdLoginSSH(sConfig *ServerConfig) {
	// SSH连接的配置信息
	user := sConfig.User
	password := sConfig.Password
	host := sConfig.Host
	//name := sConfig.Name

	// 读取本地的shell脚本文件
	scriptPath := "./bash/1.sh"
	script, err := ioutil.ReadFile(scriptPath)
	if err != nil {
		log.Fatalf("无法读取脚本文件: %v", err)
	}

	// SSH客户端配置
	config := &ssh.ClientConfig{
		User: user,
		Auth: []ssh.AuthMethod{
			ssh.Password(password),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}

	// 连接到SSH服务器
	client, err := ssh.Dial("tcp", host, config)
	if err != nil {
		log.Fatalf("无法连接到SSH服务器: %v", err)
	}
	defer client.Close()

	// 创建一个新的会话
	session, err := client.NewSession()
	if err != nil {
		log.Fatalf("无法创建SSH会话: %v", err)
	}
	defer session.Close()

	// 将shell脚本内容写入到远程服务器的临时文件中
	var remoteScriptPath = "/tmp/remote_script.sh"
	command := fmt.Sprintf("echo '%s' > %s", script, remoteScriptPath)
	if err := session.Run(command); err != nil {
		log.Fatalf("无法写入脚本文件: %v", err)
	}

	// 创建一个新的会话来运行脚本
	session, err = client.NewSession()
	if err != nil {
		log.Fatalf("无法创建SSH会话: %v", err)
	}
	defer session.Close()

	// 运行脚本文件
	var output bytes.Buffer
	session.Stdout = &output
	session.Stderr = &output
	if err := session.Run(fmt.Sprintf("bash %s", remoteScriptPath)); err != nil {
		log.Fatalf("无法运行脚本: %v", err)
	}

	// 输出运行结果
	fmt.Println(output.String())

	// 删除临时脚本文件
	session, err = client.NewSession()
	if err != nil {
		log.Fatalf("无法创建SSH会话: %v", err)
	}
	defer session.Close()
	if err := session.Run(fmt.Sprintf("rm %s", remoteScriptPath)); err != nil {
		log.Fatalf("无法删除临时脚本文件: %v", err)
	}
}
