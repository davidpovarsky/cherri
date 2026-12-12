/* Current resident memory for one controller and one owned process group.
 * Uses the installed Darwin SDK ABI; no Mach task ports or global RSS query.
 * The caller must enforce its existing timeout, limits and process ownership.
 */
#include <sys/types.h>
#include <sys/proc.h>
#include <libproc.h>
#include <errno.h>
#include <inttypes.h>
#include <limits.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

static int failed(const char *what, pid_t pid) {
    fprintf(stderr, "%s pid=%d errno=%d\n", what, pid, errno);
    return 1;
}

static int read_bsd(pid_t pid, struct proc_bsdinfo *info) {
    errno = 0;
    int count = proc_pidinfo(pid, PROC_PIDTBSDINFO, 0, info, sizeof(*info));
    if (count == sizeof(*info)) return 1;
    if (count == 0 && errno == ESRCH) return 0;
    return -1;
}

static int emit(pid_t pid, pid_t controller, pid_t group) {
    struct proc_bsdinfo before, after;
    int found = read_bsd(pid, &before);
    if (found == 0 && pid != controller) return 0;
    if (found != 1) return failed("BSD_READ_INCOMPLETE", pid);
    if (before.pbi_pid != (uint32_t)pid) return failed("PID_IDENTITY", pid);
    if (pid != controller && before.pbi_pgid != (uint32_t)group) return 0;

    struct proc_taskinfo task;
    memset(&task, 0, sizeof(task));
    errno = 0;
    int count = proc_pidinfo(pid, PROC_PIDTASKINFO, 0, &task, sizeof(task));
    int task_error = errno;
    found = read_bsd(pid, &after);
    if (found == 0 && pid != controller) return 0;
    if (found != 1) return failed("BSD_RECHECK_INCOMPLETE", pid);
    if (before.pbi_start_tvsec != after.pbi_start_tvsec ||
        before.pbi_start_tvusec != after.pbi_start_tvusec ||
        after.pbi_pid != (uint32_t)pid) return failed("PID_REUSED", pid);
    if (pid != controller && after.pbi_pgid != (uint32_t)group) return 0;
    if (count != sizeof(task)) {
        if (pid != controller && after.pbi_status == SZOMB && count == 0 &&
            (task_error == ESRCH || task_error == 0)) {
            task.pti_resident_size = 0;
        } else {
            errno = task_error;
            return failed("TASK_READ_INCOMPLETE", pid);
        }
    }
    printf("%d %u %" PRIu64 "\n", pid, after.pbi_pgid,
           (uint64_t)(task.pti_resident_size / 1024));
    return 0;
}

static int pid_argument(const char *value, pid_t *result, int allow_zero) {
    char *end = NULL;
    errno = 0;
    long parsed = strtol(value, &end, 10);
    if (errno || !*value || *end || parsed < (allow_zero ? 0 : 1) ||
        parsed > INT_MAX) return 1;
    *result = (pid_t)parsed;
    return 0;
}

int main(int argc, char **argv) {
    pid_t controller, group = 0;
    if (argc < 2 || argc > 3 || pid_argument(argv[1], &controller, 0) ||
        (argc == 3 && pid_argument(argv[2], &group, 1))) {
        fprintf(stderr, "usage: darwin-owned-rss CONTROLLER_PID [OWNED_PGID]\n");
        return 2;
    }
    if (emit(controller, controller, group)) return 1;
    if (!group) return (fflush(stdout) == 0 && !ferror(stdout)) ? 0 : 1;
    errno = 0;
    int capacity = proc_listpids(PROC_PGRP_ONLY, (uint32_t)group, NULL, 0);
    if (capacity < 0 || (capacity == 0 && errno != 0)) return failed("GROUP_SIZE", group);
    for (int attempt = 0; attempt < 8; ++attempt) {
        if (capacity > INT_MAX / 2 - 4096) return failed("GROUP_SIZE_OVERFLOW", group);
        capacity = capacity * 2 + 4096;
        pid_t *pids = calloc(1, (size_t)capacity);
        if (!pids) return failed("GROUP_ALLOCATE", group);
        errno = 0;
        int count = proc_listpids(PROC_PGRP_ONLY, (uint32_t)group, pids, capacity);
        if (count < 0 || (count == 0 && errno != 0) || count % sizeof(pid_t)) {
            free(pids);
            return failed("GROUP_READ_INCOMPLETE", group);
        }
        if (count >= capacity) { free(pids); continue; }
        for (int i = 0; i < count / (int)sizeof(pid_t); ++i) {
            if (pids[i] <= 0 || pids[i] == controller) continue;
            int duplicate = 0;
            for (int j = 0; j < i; ++j) if (pids[j] == pids[i]) duplicate = 1;
            if (!duplicate && emit(pids[i], controller, group)) {
                free(pids);
                return 1;
            }
        }
        free(pids);
        return (fflush(stdout) == 0 && !ferror(stdout)) ? 0 : 1;
    }
    return failed("GROUP_CHURN_INCOMPLETE", group);
}
