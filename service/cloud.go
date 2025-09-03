package service

import (
	"cloud/pkg/config"
	"cloud/pkg/utils"
)

func DealSsh(setting *config.Setting) {
	var servers []string
	//fmt.Println(setting)

	for _, sr := range setting.Servers {
		utils.PwdLoginSSH(&sr)
		if sr.Name == "dev" {
			servers = append(servers, sr.Host)
		}

	}
	//utils.PrivateLoginSSH(servers)
}
