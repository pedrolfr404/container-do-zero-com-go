# container-do-zero-com-go

Projeto Sistemas Operacionais II

## Executar container

```sudo mkdir -p /opt/container/rootfs```

```wget https://dl-cdn.alpinelinux.org/alpine/v3.20/releases/x86_64/alpine-minirootfs-3.20.3-x86_64.tar.gz```

```sudo tar -xzf alpine-minirootfs-\*.tar.gz -C /opt/container/rootfs```

```sudo go run main.go run /bin/sh```

## Maneiras de comprovar que o ambiente está isolado

## Maneiras de comprovar que o cgroup funciona

### 1. Teste de limite de processos (pids.max = 20)

Dentro do container, tente criar 30 processos em segundo plano com o comando:

```for i in $(seq 1 30); do sleep 60 & done```

Mensagem esperada: sh: can't fork: Resource temporarily unavailable

No Host: Você pode verificar a contagem atual, com o comando:

```cat /sys/fs/cgroup/meu-container/pids.current```

### 2. Teste Limite de CPU (cpu.max = 20%)

Dentro do container, execute:

```yes > /dev/null &```

No Host execute o monitor de processos com o comando:

```top```

Resultado esperado: o processo yes ficará limitado a no máximo 20% de CPU e não conseguirá usar 100% do núcleo

dentro do container pare o teste utilizando:

```killall yes```

### 3. Teste Limite de memória (memory.max = 100MB)

Dentro do container, execute:

```awk 'BEGIN { for(i=0; i<3000000; i++) a[i]="preenchendo memoria com texto" }'```

Em outro terminal host:

```cat /sys/fs/cgroup/meu-container/memory.current```

Resultado esperado:
O swap não foi desativado, portanto o consumo mostrado não poderá ser superior a 104857600 (100MB)

### 4. Inspeção Rápida no Host

Enquanto o container estiver em execução, você pode conferir se o PID do container realmente foi anexado ao grupo inspecionando:

Verifica se o PID do processo filho está no cgroup

```cat /sys/fs/cgroup/meu-container/cgroup.procs```

Uso atual de memória

```cat /sys/fs/cgroup/meu-container/memory.current```



## Maneiras de comprovar que o seccomp e as capabilities funcionam

### 1. Verificar capabilities, no_new_privs e seccomp

Dentro do container, execute:

```grep -E "Cap|Seccomp|NoNewPrivs" /proc/self/status```

Resultado esperado:
NoNewPrivs: 1 (processo travado, não pode ganhar privilégios)
Seccomp: 2 (modo de filtro ativo)
CapPrm, CapEff e CapBnd todos zerados (0000000000000000)

### 2. Teste de montagem de disco (bloqueado por seccomp e capabilities)

Dentro do container, tente montar um sistema de arquivos temporário com o comando:

```mount -t tmpfs tmpfs /mnt```

Resultado esperado: mount: permission denied (are you root?) ou Operation not permitted

### 3. Teste de alteração de dono de arquivo (bloqueado pelo drop de capabilities)

Dentro do container, execute:

```chown 1000 /tmp```

Resultado esperado: chown: /tmp: Operation not permitted

### 4. Teste de processo hostil alterando permissões (bloqueado pelo seccomp)

Dentro do container, execute:

```chmod 777 /tmp```

Resultado esperado: Bad system call (o kernel encerra o processo imediatamente)