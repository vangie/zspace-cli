package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/vangie/zspace-cli/internal/api"
)

func cmdDocker(ctx context.Context, c *api.Client, args []string, o opts) (any, int, error) {
	if len(args) == 0 {
		return nil, 2, errors.New("用法：zspace docker <info|ps|images|networks|projects|proxy|proxy-set|pull|load|create|op|rmi|compose|compose-create|logs|inspect|cp|exec|run|commit|tag|build|stats|top|rename|restart|stop|start|rm>\n提示：代理管理用 zspace docker-proxy setup / teardown / status")
	}
	sub := args[0]
	args = args[1:]

	nasIP := api.NASIPFrom(o.nasIP)
	proxyReachable := api.ProxyReachable(nasIP)

	// 透传给本地 docker CLI 的命令集——标准 docker 命令。
	// 覆盖 zdocker 已有的命令（ps/images/logs/exec 等）：代理可达时一律走透传，更完整。
	tcpCommands := map[string]bool{
		"ps": true, "images": true, "exec": true, "logs": true, "inspect": true,
		"cp": true, "run": true, "commit": true, "tag": true, "build": true,
		"stats": true, "top": true, "rename": true,
		"restart": true, "stop": true, "start": true, "rm": true,
	}

	if proxyReachable && tcpCommands[sub] {
		dockerHost := "tcp://" + nasIP + ":" + api.ProxyHostPort
		cmdArgs := append([]string{sub}, args...)
		cmd := exec.CommandContext(ctx, "docker", cmdArgs...)
		cmd.Env = append(os.Environ(), "DOCKER_HOST="+dockerHost)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				return nil, exitErr.ExitCode(), nil
			}
			return nil, 1, err
		}
		return nil, 0, nil
	}

	// 代理不可达：TCP 命令给出提示，zdocker 命令继续走私有 API。
	if !proxyReachable && tcpCommands[sub] {
		// op 别名：用 zdocker 回退
		zdockerOp := map[string]string{
			"restart": "restart", "stop": "stop", "start": "start", "rm": "remove",
		}
		if action, ok := zdockerOp[sub]; ok {
			if len(args) < 1 {
				return nil, 2, fmt.Errorf("用法：zspace docker %s <容器> --yes", sub)
			}
			if err := confirm(o, action+" 容器 "+args[0]); err != nil {
				return nil, 2, err
			}
			if err := c.ContainerOp(ctx, args[0], action); err != nil {
				return nil, 1, err
			}
			return map[string]any{"container": args[0], "action": action, "ok": true}, 0, nil
		}
		// logs 回退到 zdocker
		if sub == "logs" {
			if len(args) < 1 {
				return nil, 2, errors.New("用法：zspace docker logs <容器> [--tail N]")
			}
			tail := o.tail
			if tail == "" {
				tail = "100"
			}
			if err := c.ContainerLogs(ctx, args[0], tail, os.Stdout); err != nil {
				return nil, 1, err
			}
			return nil, 0, nil
		}
		// inspect 回退到 zdocker
		if sub == "inspect" {
			if len(args) < 1 {
				return nil, 2, errors.New("用法：zspace docker inspect <容器>")
			}
			return call(c.ContainerInspect(ctx, args[0]))
		}
		// 其余 TCP 命令（cp/exec/run/build...）无法回退
		return nil, 1, fmt.Errorf("docker %s 需要 TCP 代理，请先运行：zspace docker setup --yes", sub)
	}

	switch sub {
	case "info":
		status, err := c.SystemStatus(ctx)
		if err != nil {
			return nil, 1, err
		}
		info, err := c.DockerInfo(ctx)
		if err != nil {
			return nil, 1, err
		}
		sys, err := c.SystemInfo(ctx)
		if err != nil {
			return nil, 1, err
		}
		return map[string]any{"status": status, "versions": info, "engine": sys}, 0, nil
	case "proxy":
		cfg, err := c.ProxyConfig(ctx)
		if err != nil {
			return nil, 1, err
		}
		return cfg, 0, nil
	case "proxy-set":
		if err := confirm(o, "修改 Docker 引擎代理"); err != nil {
			return nil, 2, err
		}
		cfg, err := proxyConfigFromFlags(o)
		if err != nil {
			return nil, 2, err
		}
		if err := c.SaveProxyConfig(ctx, cfg); err != nil {
			return nil, 1, err
		}
		waitCtx, cancel := context.WithTimeout(ctx, 3*time.Minute)
		defer cancel()
		info, err := c.WaitDockerReady(waitCtx, api.ProxyURL(cfg.HTTP), api.ProxyURL(cfg.HTTPS))
		if err != nil {
			return map[string]any{"saved": true, "restart": "timeout"}, 1, err
		}
		got, err := c.ProxyConfig(ctx)
		if err != nil {
			return map[string]any{
				"saved": true, "restart": "done",
				"http_proxy": info["HttpProxy"], "https_proxy": info["HttpsProxy"],
				"read_error": err.Error(),
			}, 1, nil
		}
		return map[string]any{
			"saved": true, "restart": "done", "proxy": got,
			"http_proxy": info["HttpProxy"], "https_proxy": info["HttpsProxy"],
		}, 0, nil
	case "ps":
		return call(c.Containers(ctx))
	case "images":
		return call(c.Images(ctx))
	case "networks":
		return call(c.Networks(ctx))
	case "projects":
		return call(c.Projects(ctx))
	case "pull":
		if len(args) < 1 {
			return nil, 2, errors.New("用法：zspace docker pull <镜像>")
		}
		if err := confirm(o, "拉取镜像 "+args[0]); err != nil {
			return nil, 2, err
		}
		task, err := c.PullImage(ctx, args[0])
		if err != nil {
			return nil, 1, err
		}
		id := fmt.Sprint(task["id"])
		waitCtx, cancel := context.WithTimeout(ctx, 10*time.Minute)
		defer cancel()
		final, err := c.WaitPull(waitCtx, id)
		if err != nil {
			return map[string]any{"task": task, "error": err.Error()}, 1, nil
		}
		return map[string]any{"task": task, "final": final}, 0, nil
	case "load":
		if len(args) < 1 {
			return nil, 2, errors.New("用法：zspace docker load <NAS上的tar路径> --yes")
		}
		if err := confirm(o, "导入镜像 "+args[0]); err != nil {
			return nil, 2, err
		}
		file := c.HostPath(args[0])
		if err := c.ImportImage(ctx, file); err != nil {
			return nil, 1, err
		}
		return map[string]any{"image_file": file, "imported": true}, 0, nil
	case "create":
		if len(args) < 2 {
			return nil, 2, errors.New("用法：zspace docker create <镜像> <名字> --yes [--publish 宿主机:容器] [--volume 宿主机:容器[:ro]] [--env NAME=VALUE] [--network bridge] [--restart no|always|unless-stopped|on-failure]")
		}
		if err := confirm(o, "创建容器 "+args[1]); err != nil {
			return nil, 2, err
		}
		body := map[string]any{}
		if err := api.ApplyContainerSpec(body, api.ContainerSpec{
			Publish: o.publish, Volumes: hostVolumes(c, o.volumes), Env: o.env,
			Network: o.network, Restart: o.restart,
		}); err != nil {
			return nil, 2, err
		}
		return call(c.CreateContainer(ctx, args[1], args[0], body))
	case "op":
		if len(args) < 2 {
			return nil, 2, fmt.Errorf("用法：zspace docker op <action> <容器ID> --yes\naction：%s", strings.Join(api.ContainerActions, ", "))
		}
		if err := confirm(o, args[0]+" 容器 "+args[1]); err != nil {
			return nil, 2, err
		}
		if err := c.ContainerOp(ctx, args[1], args[0]); err != nil {
			return nil, 1, err
		}
		return map[string]any{"container_id": args[1], "action": args[0], "ok": true}, 0, nil
	case "rmi":
		if len(args) < 1 {
			return nil, 2, errors.New("用法：zspace docker rmi <镜像ID> --yes")
		}
		if err := confirm(o, "删除镜像 "+args[0]); err != nil {
			return nil, 2, err
		}
		if err := c.RemoveImage(ctx, args[0], o.force); err != nil {
			return nil, 1, err
		}
		return map[string]any{"image_id": args[0], "removed": true}, 0, nil
	case "compose-create":
		if len(args) < 3 {
			return nil, 2, errors.New("用法：zspace docker compose-create <项目名> <yaml文件> <NAS目录> --yes")
		}
		if err := confirm(o, "创建 Compose 项目 "+args[0]); err != nil {
			return nil, 2, err
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			return nil, 1, err
		}
		return call(c.CreateProject(ctx, api.ComposeProject{
			Name: args[0], Config: string(raw), Path: args[2], Start: o.start,
		}))
	case "compose":
		if len(args) < 2 {
			return nil, 2, errors.New("用法：zspace docker compose <start|stop|restart|delete|rebuild> <项目ID> --yes")
		}
		if err := confirm(o, args[0]+" Compose 项目 "+args[1]); err != nil {
			return nil, 2, err
		}
		if err := c.ComposeOp(ctx, args[1], args[0]); err != nil {
			return nil, 1, err
		}
		return map[string]any{"project_id": args[1], "action": args[0], "ok": true}, 0, nil

	case "setup":
		return nil, 2, errors.New("代理管理已移至独立命令：zspace docker-proxy setup --yes")

	case "teardown":
		return nil, 2, errors.New("代理管理已移至独立命令：zspace docker-proxy teardown --yes")

	default:
		return nil, 2, fmt.Errorf("未知子命令 docker %s", sub)
	}
}

// cmdDockerProxy 管理 NAS 上的 Docker TCP 代理容器（与标准 docker 命令空间隔离）。
func cmdDockerProxy(ctx context.Context, c *api.Client, args []string, o opts) (any, int, error) {
	nasIP := api.NASIPFrom(o.nasIP)
	if len(args) == 0 {
		return nil, 2, errors.New("用法：zspace docker-proxy <setup|teardown|status> [--nas-ip IP]")
	}
	sub := args[0]
	switch sub {
	case "setup":
		if err := confirm(o, "在 NAS 上启动 Docker TCP 代理容器"); err != nil {
			return nil, 2, err
		}
		already, err := c.SetupProxy(ctx, nasIP)
		if err != nil {
			return nil, 1, err
		}
		tcpHost := api.DockerTCPHost(nasIP)
		if already {
			fmt.Fprintf(os.Stderr, "✓ docker-proxy 已在运行，端口可达\n")
		} else {
			fmt.Fprintf(os.Stderr, "✓ docker-proxy 已启动，端口可达\n")
		}
		fmt.Printf("export DOCKER_HOST=%s\n", tcpHost)
		return map[string]any{
			"docker_host":     tcpHost,
			"already_running": already,
			"tip":             "运行上面的 export，之后 docker exec / logs / cp 等全部可用",
		}, 0, nil

	case "teardown":
		if err := confirm(o, "停止并删除 docker-proxy 容器"); err != nil {
			return nil, 2, err
		}
		found, err := c.TeardownProxy(ctx)
		if err != nil {
			return nil, 1, err
		}
		if !found {
			fmt.Fprintln(os.Stderr, "docker-proxy 容器不存在，无需清理")
		} else {
			fmt.Fprintln(os.Stderr, "✓ docker-proxy 已停止并删除")
		}
		return map[string]any{"found": found, "removed": found}, 0, nil

	case "status":
		reachable := api.ProxyReachable(nasIP)
		tcpHost := api.DockerTCPHost(nasIP)
		// 检查容器是否存在
		containers, err := c.Containers(ctx)
		containerState := "not found"
		if err == nil {
			for _, ct := range containers {
				names, _ := ct["Names"].([]any)
				for _, n := range names {
					if fmt.Sprint(n) == "/"+api.ProxyContainerName {
						containerState = fmt.Sprint(ct["State"])
					}
				}
			}
		}
		return map[string]any{
			"container":   containerState,
			"port":        api.DockerTCPAddr(nasIP),
			"reachable":   reachable,
			"docker_host": tcpHost,
		}, 0, nil

	default:
		return nil, 2, fmt.Errorf("未知子命令 docker-proxy %s，可选：setup, teardown, status", sub)
	}
}

func proxyConfigFromFlags(o opts) (api.ProxyConfig, error) {
	if o.proxyOff && (o.httpProxy != "" || o.httpsProxy != "") {
		return api.ProxyConfig{}, errors.New("--off 与 --http-proxy、--https-proxy 不能同时用")
	}
	if o.proxyOff {
		return api.ProxyConfig{Status: "0"}, nil
	}
	if o.httpProxy == "" && o.httpsProxy == "" {
		return api.ProxyConfig{}, errors.New("用法：zspace docker proxy-set --http-proxy 主机:端口 --yes")
	}
	httpURL, httpPort, err := splitProxy(o.httpProxy)
	if err != nil {
		return api.ProxyConfig{}, err
	}
	httpsProxy := o.httpsProxy
	if httpsProxy == "" {
		httpsProxy = o.httpProxy
	}
	httpsURL, httpsPort, err := splitProxy(httpsProxy)
	if err != nil {
		return api.ProxyConfig{}, err
	}
	return api.ProxyConfig{
		Status:   "1",
		HTTP:     api.ProxyEndpoint{URL: httpURL, Port: httpPort},
		HTTPS:    api.ProxyEndpoint{URL: httpsURL, Port: httpsPort},
		Username: o.proxyUser,
		Password: o.proxyPassword,
	}, nil
}

func splitProxy(raw string) (host, port string, err error) {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "http://")
	raw = strings.TrimPrefix(raw, "https://")
	host, port, ok := strings.Cut(raw, ":")
	if !ok || host == "" || port == "" || strings.Contains(port, ":") {
		return "", "", fmt.Errorf("代理 %q 需要 主机:端口", raw)
	}
	return host, port, nil
}

// 让 json.RawMessage 在人工输出时也能被编码。printHuman 对 docker 走 printJSON。
var _ = json.Marshal

// hostVolumes 把 --volume 里的宿主机部分从文件接口路径换成宿主机路径。
func hostVolumes(c *api.Client, vols []string) []string {
	out := make([]string, 0, len(vols))
	for _, v := range vols {
		if i := strings.Index(v, ":"); i > 0 {
			v = c.HostPath(v[:i]) + v[i:]
		}
		out = append(out, v)
	}
	return out
}
