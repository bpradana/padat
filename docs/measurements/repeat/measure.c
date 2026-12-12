#define _GNU_SOURCE
#include <errno.h>
#include <stdio.h>
#include <sys/resource.h>
#include <sys/wait.h>
#include <time.h>
#include <unistd.h>

static double seconds(struct timespec ts) {
    return (double)ts.tv_sec + (double)ts.tv_nsec / 1e9;
}

static double cpu_seconds(struct timeval ts) {
    return (double)ts.tv_sec + (double)ts.tv_usec / 1e6;
}

int main(int argc, char **argv) {
    struct timespec start, stop;
    struct rusage usage;
    int status;
    pid_t pid, waited;
    if (argc < 2 || clock_gettime(CLOCK_MONOTONIC, &start) != 0)
        return 1;
    pid = fork();
    if (pid == 0) {
        execvp(argv[1], argv + 1);
        perror(argv[1]);
        _exit(127);
    }
    if (pid < 0) {
        perror("fork");
        return 1;
    }
    do {
        waited = wait4(pid, &status, 0, &usage);
    } while (waited < 0 && errno == EINTR);
    if (waited < 0 || clock_gettime(CLOCK_MONOTONIC, &stop) != 0)
        return 1;
    if (!WIFEXITED(status))
        return 1;
    if (WEXITSTATUS(status) != 0)
        return WEXITSTATUS(status);
    printf("%.9f %.6f %ld\n", seconds(stop) - seconds(start),
           cpu_seconds(usage.ru_utime) + cpu_seconds(usage.ru_stime), usage.ru_maxrss);
    return 0;
}
