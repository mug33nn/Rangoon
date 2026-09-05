#!/bin/bash

echo "=== Compiling Mach-O Test Payloads ==="
echo ""

# [1] Compile object file (fix main warning)
echo "[1] Compiling object file..."
cat > hello_object.c << 'EOF'
#include <stdio.h>
#include <stdlib.h>
#include <unistd.h>
#include <sys/utsname.h>

void go(char* args, int len) {
    printf("╔══════════════════════════════════════════╗\n");
    printf("║     Hello from Mach-O Object File!       ║\n");
    printf("╚══════════════════════════════════════════╝\n");
    
    if (args && len > 0) {
        printf("[+] Arguments: %s\n", args);
    }
    
    struct utsname uts;
    if (uname(&uts) == 0) {
        printf("[+] System: %s %s %s\n", uts.sysname, uts.release, uts.machine);
    }
    
    printf("[+] User: %s\n", getenv("USER"));
    printf("[+] UID: %d\n", getuid());
    printf("[+] PID: %d\n", getpid());
    
    char cwd[1024];
    if (getcwd(cwd, sizeof(cwd)) != NULL) {
        printf("[+] CWD: %s\n", cwd);
    }
    
    printf("[+] Object file executed successfully!\n");
}

int main(void) {
    go(NULL, 0);
    return 0;
}
EOF

gcc -c hello_object.c -o hello_object.o
if [ $? -eq 0 ]; then
    echo "✓ Object file compiled"
else
    echo "✗ Object file compilation failed"
    exit 1
fi

# [2] Compile dylib (pure C - no Objective-C)
echo ""
echo "[2] Compiling dylib..."
cat > hello_dylib.c << 'EOF'
#include <stdio.h>
#include <stdlib.h>
#include <unistd.h>
#include <sys/utsname.h>

__attribute__((constructor))
static void hello_init(void) {
    printf("╔══════════════════════════════════════════╗\n");
    printf("║     Hello from Mach-O Dylib!            ║\n");
    printf("╚══════════════════════════════════════════╝\n");
    
    struct utsname uts;
    if (uname(&uts) == 0) {
        printf("[+] System: %s %s %s\n", uts.sysname, uts.release, uts.machine);
    }
    
    char hostname[256];
    if (gethostname(hostname, sizeof(hostname)) == 0) {
        printf("[+] Hostname: %s\n", hostname);
    }
    
    printf("[+] User: %s\n", getenv("USER"));
    printf("[+] Home: %s\n", getenv("HOME"));
    printf("[+] PID: %d\n", getpid());
    printf("[+] Dylib loaded successfully!\n");
}

__attribute__((destructor))
static void hello_cleanup(void) {
    printf("[+] Dylib unloaded\n");
}
EOF

clang -dynamiclib hello_dylib.c -o hello_dylib.dylib
if [ $? -eq 0 ]; then
    echo "✓ Dylib compiled"
else
    echo "✗ Dylib compilation failed"
    exit 1
fi

# [3] Compile executable
echo ""
echo "[3] Compiling executable..."
cat > hello_exec.c << 'EOF'
#include <stdio.h>
#include <stdlib.h>
#include <unistd.h>
#include <sys/utsname.h>

int main(int argc, char* argv[]) {
    printf("╔══════════════════════════════════════════╗\n");
    printf("║     Hello from Mach-O Executable!        ║\n");
    printf("╚══════════════════════════════════════════╝\n");
    
    if (argc > 1) {
        printf("[+] Arguments:\n");
        for (int i = 1; i < argc; i++) {
            printf("    arg[%d]: %s\n", i, argv[i]);
        }
    }
    
    struct utsname uts;
    if (uname(&uts) == 0) {
        printf("[+] System: %s %s %s\n", uts.sysname, uts.release, uts.machine);
    }
    
    printf("[+] User: %s\n", getenv("USER"));
    printf("[+] Home: %s\n", getenv("HOME"));
    printf("[+] Shell: %s\n", getenv("SHELL"));
    printf("[+] PID: %d\n", getpid());
    printf("[+] PPID: %d\n", getppid());
    printf("[+] Executable completed successfully!\n");
    
    return 0;
}
EOF

clang hello_exec.c -o hello_exec
if [ $? -eq 0 ]; then
    echo "✓ Executable compiled"
else
    echo "✗ Executable compilation failed"
    exit 1
fi

# [4] Verify files
echo ""
echo "[4] Verifying files:"
file hello_object.o
file hello_dylib.dylib
file hello_exec

# [5] Test executable locally
echo ""
echo "[5] Testing executable locally:"
./hello_exec local-test

# [6] Create base64 files
echo ""
echo "[6] Creating base64 files..."
base64 -i hello_object.o | tr -d '\n' > hello_object.b64
base64 -i hello_dylib.dylib | tr -d '\n' > hello_dylib.b64
base64 -i hello_exec | tr -d '\n' > hello_exec.b64
echo "✓ Base64 files created"

echo ""
echo "=== Compilation Complete ==="
echo ""
echo "File sizes:"
ls -lh hello_object.o hello_dylib.dylib hello_exec hello_object.b64 hello_dylib.b64 hello_exec.b64