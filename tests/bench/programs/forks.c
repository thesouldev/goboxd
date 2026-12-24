#include <stdio.h>
#include <sys/types.h>
#include <unistd.h>

/* Prints how many children could be started before fork failed. */
int main(void) {
    int n = 0;
    for (; n < 5000; n++) {
        pid_t pid = fork();
        if (pid < 0) break;
        if (pid == 0) {
            pause();
            _exit(0);
        }
    }
    printf("%d\n", n);
    fflush(stdout);
    return 0;
}
