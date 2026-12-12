#ifdef _WIN32
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

typedef struct lin_T_RtPlatChanSync lin_T_RtPlatChanSync;
typedef struct lin_T_RtTypeDesc lin_T_RtTypeDesc;
typedef struct lin_T_RtGcRootFrame lin_T_RtGcRootFrame;
typedef struct lin_T_RtGcHeader lin_T_RtGcHeader;
typedef struct lin_T_RtDeferEntry lin_T_RtDeferEntry;
typedef struct lin_T_RtString lin_T_RtString;
typedef struct lin_T_RtStringBuilder lin_T_RtStringBuilder;
typedef struct lin_T_RtList lin_T_RtList;
typedef struct lin_T_RtSlice lin_T_RtSlice;
typedef struct lin_T_RtMap lin_T_RtMap;
typedef struct lin_T_RtMutex lin_T_RtMutex;
typedef struct lin_T_RtSelectSignal lin_T_RtSelectSignal;
typedef struct lin_T_RtChanWaitNode lin_T_RtChanWaitNode;
typedef struct lin_T_RtSelectCase lin_T_RtSelectCase;
typedef struct lin_T_RtChannel lin_T_RtChannel;
typedef struct lin_T_RtTask lin_T_RtTask;
typedef struct lin_E_AttrTarget lin_E_AttrTarget;
typedef struct lin_E_TargetOS lin_E_TargetOS;
typedef struct lin_E_TargetArch lin_E_TargetArch;
typedef struct lin_E_BuildMode lin_E_BuildMode;
typedef struct lin_E_Ordering lin_E_Ordering;
typedef struct lin_E_ChanSendError lin_E_ChanSendError;
typedef struct lin_E_TrySend lin_E_TrySend;
typedef void (*lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)(void *);
typedef uint64_t (*lin_CF_CFunc_Fn_RawPtr__CVoid__U64)(void *);
typedef bool (*lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool)(void *, void *);
typedef void (*lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Unit)(void *, void *);
typedef void (*lin_CF_CFunc_Fn__Unit)(void);
typedef uint32_t (*lin_CF_CFunc_Fn_RawPtr__CVoid__U32)(void *);

typedef struct { uint8_t data[4096]; } lin_Arr_U8_4096;
typedef struct { char data[128]; } lin_Arr_CChar_128;
typedef struct { char data[512]; } lin_Arr_CChar_512;
typedef struct { uint8_t data[320]; } lin_Arr_U8_320;
typedef struct { char data[32]; } lin_Arr_CChar_32;
typedef struct { char data[64]; } lin_Arr_CChar_64;
typedef struct { char data[4]; } lin_Arr_CChar_4;
typedef struct { lin_T_RtChannel * data[64]; } lin_Arr_RawPtr__RtChannel_64;
typedef struct { uint16_t data[512]; } lin_Arr_U16_512;
struct lin_T_RtPlatChanSync {
    void * f_lock;
    void * f_notEmpty;
    void * f_notFull;
};
struct lin_T_RtTypeDesc {
    char * f_name;
    size_t f_size;
    size_t f_ptrCount;
    size_t * f_ptrOffsets;
    lin_CF_CFunc_Fn_RawPtr__CVoid__Unit f_trace;
};
struct lin_T_RtGcRootFrame {
    lin_T_RtGcRootFrame * f_prev;
    size_t f_count;
    void * * * f_slots;
    void * f_tracedAddr;
    lin_CF_CFunc_Fn_RawPtr__CVoid__Unit f_tracedFn;
};
struct lin_T_RtGcHeader {
    lin_T_RtGcHeader * f_next;
    lin_T_RtTypeDesc * f_desc;
    uint8_t f_marked;
};
struct lin_T_RtDeferEntry {
    lin_CF_CFunc_Fn_RawPtr__CVoid__Unit f_fn;
    lin_CF_CFunc_Fn_RawPtr__CVoid__Unit f_trace;
    size_t f_prevTopOff;
    size_t f_prevUsed;
    size_t f_envSize;
    size_t f_pad;
};
struct lin_T_RtString {
    char * f_data;
    int64_t f_len;
    uint8_t f_heap;
};
struct lin_T_RtStringBuilder {
    char * f_data;
    int64_t f_len;
    int64_t f_cap;
};
struct lin_T_RtList {
    void * f_data;
    int64_t f_len;
    int64_t f_cap;
    size_t f_elemSize;
    int f_elemKind;
    lin_T_RtTypeDesc * f_elemDesc;
};
struct lin_T_RtSlice {
    void * f_data;
    int64_t f_len;
};
struct lin_T_RtMap {
    uint8_t * f_states;
    uint8_t * f_keys;
    uint8_t * f_vals;
    int64_t f_len;
    int64_t f_cap;
    size_t f_keySize;
    size_t f_valSize;
    lin_CF_CFunc_Fn_RawPtr__CVoid__U64 f_hash;
    lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool f_eq;
    int f_keyKind;
    lin_T_RtTypeDesc * f_keyDesc;
    int f_valKind;
    lin_T_RtTypeDesc * f_valDesc;
};
struct lin_T_RtMutex {
    void * f_val;
    size_t f_valSize;
    int f_valKind;
    lin_T_RtTypeDesc * f_valDesc;
    void * f_osLock;
};
struct lin_T_RtSelectSignal {
    void * f_lock;
    void * f_cond;
    bool f_notified;
    bool f_inited;
};
struct lin_T_RtChanWaitNode {
    lin_T_RtSelectSignal * f_sig;
    lin_T_RtChanWaitNode * f_next;
};
struct lin_T_RtSelectCase {
    lin_T_RtChannel * f_ch;
    int f_kind;
    void * f_valPtr;
};
struct lin_T_RtChannel {
    uint8_t * f_buf;
    int64_t f_cap;
    int64_t f_head;
    int64_t f_count;
    size_t f_elemSize;
    int f_elemKind;
    lin_T_RtTypeDesc * f_elemDesc;
    bool f_closed;
    void * f_osSync;
    lin_T_RtChanWaitNode * f_waiters;
};
struct lin_T_RtTask {
    lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Unit f_fn;
    void * f_env;
    void * f_res;
    size_t f_resSize;
    int f_resKind;
    lin_T_RtTypeDesc * f_resDesc;
    bool f_panicked;
    lin_T_RtString f_panicMsg;
    bool f_joined;
    void * f_osThread;
};
struct lin_E_AttrTarget {
    int32_t tag;
};
struct lin_E_TargetOS {
    int32_t tag;
};
struct lin_E_TargetArch {
    int32_t tag;
};
struct lin_E_BuildMode {
    int32_t tag;
};
struct lin_E_Ordering {
    int32_t tag;
};
struct lin_E_ChanSendError {
    int32_t tag;
};
struct lin_E_TrySend {
    int32_t tag;
};

typedef struct { lin_T_RtChanWaitNode data[64]; } lin_Arr_RtChanWaitNode_64;
lin_T_RtList * lin_list_new_traced(size_t v_elemSizeIn, int64_t v_initCapIn, int v_kind, lin_T_RtTypeDesc * v_elemDesc);
lin_T_RtList * lin_list_new(size_t v_elemSize, int64_t v_initCap);
void lin_list_ensure(lin_T_RtList * v_lPtr, int64_t v_need);
void lin_list_check_bounds(int64_t v_idx, int64_t v_len);
lin_T_RtSlice lin_list_slice(lin_T_RtList * v_lPtr, int64_t v_startIn, int64_t v_endIn);
lin_T_RtSlice lin_slice_sub(lin_T_RtSlice v_s, int64_t v_startIn, int64_t v_endIn, size_t v_elemSize);
uint64_t lin_hash_i64(void * v_key);
bool lin_eq_i64_ptr(void * v_a, void * v_b);
uint64_t lin_hash_str(void * v_key);
bool lin_eq_str_ptr(void * v_a, void * v_b);
static void lin_fn_MapAllocBuckets(lin_T_RtMap * v_mPtr, int64_t v_cap);
lin_T_RtMap * lin_map_new_traced2(size_t v_keySizeIn, size_t v_valSize, lin_CF_CFunc_Fn_RawPtr__CVoid__U64 v_hashFn, lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool v_eqFn, int v_keyKind, lin_T_RtTypeDesc * v_keyDesc, int v_valKind, lin_T_RtTypeDesc * v_valDesc);
lin_T_RtMap * lin_map_new_traced(size_t v_keySizeIn, size_t v_valSize, lin_CF_CFunc_Fn_RawPtr__CVoid__U64 v_hashFn, lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool v_eqFn, int v_keyKind, int v_valKind, lin_T_RtTypeDesc * v_valDesc);
lin_T_RtMap * lin_map_new(size_t v_keySize, size_t v_valSize, lin_CF_CFunc_Fn_RawPtr__CVoid__U64 v_hashFn, lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool v_eqFn);
static void lin_fn_MapRehash(lin_T_RtMap * v_mPtr, int64_t v_newCap);
void lin_map_set(lin_T_RtMap * v_mPtr, void * v_key, void * v_val);
static int64_t lin_fn_MapFind(lin_T_RtMap * v_mPtr, void * v_key);
bool lin_map_get(lin_T_RtMap * v_mPtr, void * v_key, void * v_outVal);
bool lin_map_has(lin_T_RtMap * v_mPtr, void * v_key);
bool lin_map_delete(lin_T_RtMap * v_mPtr, void * v_key);
int64_t lin_map_len(lin_T_RtMap * v_mPtr);
int64_t lin_map_cap(lin_T_RtMap * v_mPtr);
bool lin_map_entry_at(lin_T_RtMap * v_mPtr, int64_t v_idx, void * v_outKey, void * v_outVal);
size_t lin_defer_mark(void);
void lin_defer_push(lin_CF_CFunc_Fn_RawPtr__CVoid__Unit v_fn, lin_CF_CFunc_Fn_RawPtr__CVoid__Unit v_trace, void * v_env, size_t v_envSize);
void lin_defer_run_until(size_t v_mark);
static void lin_fn_DeferMarkGcEntries(void);
size_t lin_rt_defer_used(void);
void lin_rt_defer_restore(size_t v_topOff, size_t v_used);
static void lin_fn_DeferResetThread(void);
static void lin_fn_DeferCleanupThread(void);
static void lin_fn_TraceStringBuilder(void * v_raw);
static void lin_fn_TraceList(void * v_raw);
static void lin_fn_TraceMap(void * v_raw);
static void lin_fn_TraceChannel(void * v_raw);
static void lin_fn_TraceMutex(void * v_raw);
static void lin_fn_TraceTask(void * v_raw);
static void lin_fn_GcMarkElem(uint8_t * v_elem, int v_kind, lin_T_RtTypeDesc * v_desc);
static void lin_fn_GcMarkPtr(void * v_payload);
void lin_gc_mark(void * v_payload);
void lin_gc_mark_str(lin_T_RtString v_s);
void lin_gc_trace_str(void * v_raw);
static void lin_fn_GcCollectLocked(void);
void lin_gc_collect(void);
static void * lin_fn_GcAllocRaw(lin_T_RtTypeDesc * v_desc, size_t v_payloadSize);
void * lin_gc_alloc(lin_T_RtTypeDesc * v_desc);
void lin_gc_shutdown(void);
size_t lin_gc_live_objects(void);
int lin_rt_gc_inhibit_get(void);
void lin_rt_gc_inhibit_set(int v_v);
void * lin_rt_gc_alloc_bytes(size_t v_sz);
_Noreturn void lin_os_exit(int64_t v_code);
_Noreturn void lin_panic(lin_T_RtString v_msg);
static void lin_fn_TestFailCstr(char * v_msg);
void lin_assert(bool v_cond, lin_T_RtString v_msg);
void lin_assert_eq_i64(int64_t v_actual, int64_t v_expected);
void lin_assert_eq_f64(double v_actual, double v_expected);
void lin_assert_eq_bool(bool v_actual, bool v_expected);
void lin_assert_eq_str(lin_T_RtString v_actual, lin_T_RtString v_expected);
void lin_assert_ne_i64(int64_t v_actual, int64_t v_expected);
void lin_assert_ne_f64(double v_actual, double v_expected);
void lin_assert_ne_bool(bool v_actual, bool v_expected);
void lin_assert_ne_str(lin_T_RtString v_actual, lin_T_RtString v_expected);
lin_T_RtString lin_test_temp_dir(lin_T_RtString v_testName);
void lin_bench_keep(void * v_p);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern void InitializeSRWLock(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern void AcquireSRWLockExclusive(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern void ReleaseSRWLockExclusive(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern void InitializeConditionVariable(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int SleepConditionVariableSRW(void *, void *, uint32_t, uint32_t);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern void WakeConditionVariable(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern void WakeAllConditionVariable(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern void * GetStdHandle(int);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int GetConsoleMode(void *, uint32_t *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int WriteConsoleW(void *, uint16_t *, uint32_t, uint32_t *, void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int MultiByteToWideChar(uint32_t, uint32_t, char *, int, uint16_t *, int);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int WriteFile(void *, void *, uint32_t, uint32_t *, void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int ReadFile(void *, void *, uint32_t, uint32_t *, void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int SetConsoleCP(uint32_t);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int SetConsoleOutputCP(uint32_t);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern uint32_t GetConsoleCP(void);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern uint32_t GetConsoleOutputCP(void);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int QueryPerformanceCounter(int64_t *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int QueryPerformanceFrequency(int64_t *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int CreateDirectoryA(char *, void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern uint32_t GetFileAttributesA(char *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int RemoveDirectoryA(char *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern void * FindFirstFileA(char *, uint8_t *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int FindNextFileA(void *, uint8_t *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int FindClose(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern void * CreateThread(void *, size_t, lin_CF_CFunc_Fn_RawPtr__CVoid__U32, void *, uint32_t, uint32_t *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern uint32_t WaitForSingleObject(void *, uint32_t);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int CloseHandle(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
void lin_plat_gc_lock(void);
void lin_plat_gc_unlock(void);
static void lin_fn_WinWriteHandleRaw(int v_stdId, char * v_data, int64_t v_len, bool v_nl);
void lin_plat_write_stdout(char * v_data, int64_t v_len, bool v_nl);
void lin_plat_write_stderr(char * v_data, int64_t v_len, bool v_nl);
void lin_plat_write_panic(char * v_data, int64_t v_len);
void lin_plat_flush_stdout(void);
void lin_os_write_stdout(lin_T_RtString v_s);
static bool lin_fn_PlatReadStdinByte(uint8_t * v_outByte);
lin_T_RtString lin_os_read_stdin_line(void);
static int64_t lin_fn_PlatReadStdinExact(uint8_t * v_buf, int64_t v_n);
lin_T_RtString lin_os_read_stdin_bytes(int64_t v_n);
static void lin_fn_WinRestoreConsoleUtf8(void);
static void lin_fn_PlatInitConsoleUtf8(void);
void lin_set_args(int v_argc, char * * v_argv);
static void lin_fn_ListPushRtString(lin_T_RtList * v_lPtr, lin_T_RtString v_s);
lin_T_RtList * lin_os_args(void);
lin_T_RtString lin_os_env(lin_T_RtString v_name);
lin_T_RtString lin_os_read_file(lin_T_RtString v_path);
bool lin_os_write_file(lin_T_RtString v_path, lin_T_RtString v_content);
void * lin_fs_open(lin_T_RtString v_path, lin_T_RtString v_mode);
int64_t lin_fs_write(void * v_fp, lin_T_RtString v_content);
lin_T_RtString lin_fs_read_chunk(void * v_fp, int64_t v_cap);
void lin_fs_close(void * v_fp);
bool lin_os_is_dir(lin_T_RtString v_path);
static bool lin_fn_IsDotOrDotDot(char * v_name);
static int lin_fn_PlatCmpRtStr(lin_T_RtString v_a, lin_T_RtString v_b);
static void lin_fn_PlatSortRtStrings(lin_T_RtString * v_arr, int64_t v_count);
lin_T_RtList * lin_os_list_dir(lin_T_RtString v_dir);
static void lin_fn_PlatMkdirSingle(char * v_path);
bool lin_os_mkdir_all(lin_T_RtString v_dir);
bool lin_os_remove(lin_T_RtString v_path);
int64_t lin_os_now_nanos(void);
int64_t lin_os_run_cmd(lin_T_RtString v_cmd);
lin_T_RtString lin_os_host_os(void);
lin_T_RtString lin_os_host_arch(void);
void lin_bench_run(char * v_name, lin_CF_CFunc_Fn__Unit v_fn);
void lin_bench_iter(lin_T_RtString v_name, int64_t v_bytesPerOp, lin_CF_CFunc_Fn_RawPtr__CVoid__Unit v_fn, void * v_env);
void * lin_plat_mutex_create(void);
void lin_plat_mutex_lock(void * v_m);
void lin_plat_mutex_unlock(void * v_m);
void * lin_plat_chan_create(void);
void lin_plat_chan_lock(void * v_s);
void lin_plat_chan_unlock(void * v_s);
void lin_plat_chan_wait_not_empty(void * v_s);
void lin_plat_chan_wait_not_full(void * v_s);
void lin_plat_chan_signal_not_empty(void * v_s);
void lin_plat_chan_signal_not_full(void * v_s);
void lin_plat_chan_broadcast_all(void * v_s);
void * lin_plat_cond_create(void);
void lin_plat_cond_wait(void * v_c, void * v_lock);
void lin_plat_cond_signal(void * v_c);
static uint32_t lin_fn_WinThreadEntry(void * v_arg);
void * lin_plat_thread_spawn(void * v_taskPtr);
void lin_plat_thread_join(void * v_handle);
static char * lin_fn_GcAllocRawBytes(int64_t v_sz);
lin_T_RtString lin_str_concat(lin_T_RtString v_a, lin_T_RtString v_b);
uint8_t lin_str_byte_at(lin_T_RtString v_s, int64_t v_idx);
lin_T_RtString lin_str_slice(lin_T_RtString v_s, int64_t v_startIn, int64_t v_endIn);
bool lin_str_contains(lin_T_RtString v_s, lin_T_RtString v_sub);
lin_T_RtString lin_i64_to_str(int64_t v_n);
void * lin_raw_alloc(int64_t v_bytes);
void lin_raw_free(void * v_ptr);
uint8_t * lin_str_as_raw_ptr(lin_T_RtString v_s);
uint8_t * lin_str_to_cstr(lin_T_RtString v_s);
lin_T_RtString lin_str_from_cstr(uint8_t * v_p);
lin_T_RtString lin_str_from_bytes(uint8_t * v_p, int64_t v_len);
lin_T_RtStringBuilder * lin_sb_new(void);
static void lin_fn_SbGrow(lin_T_RtStringBuilder * v_sbPtr, int64_t v_extra);
void lin_sb_append(lin_T_RtStringBuilder * v_sbPtr, lin_T_RtString v_s);
static void lin_fn_SbAppendCstrLen(lin_T_RtStringBuilder * v_sbPtr, char * v_p, int64_t v_len);
void lin_sb_append_i64(lin_T_RtStringBuilder * v_sbPtr, int64_t v_n);
void lin_sb_append_u64(lin_T_RtStringBuilder * v_sbPtr, uint64_t v_n);
void lin_sb_append_f64(lin_T_RtStringBuilder * v_sbPtr, double v_v);
void lin_sb_append_bool(lin_T_RtStringBuilder * v_sbPtr, bool v_b);
void lin_sb_append_char(lin_T_RtStringBuilder * v_sbPtr, uint32_t v_c);
void lin_sb_append_rune(lin_T_RtStringBuilder * v_sbPtr, uint32_t v_cp);
int64_t lin_sb_len(lin_T_RtStringBuilder * v_sbPtr);
lin_T_RtString lin_sb_build(lin_T_RtStringBuilder * v_sbPtr);
void lin_print_i64(int64_t v_v, bool v_nl);
void lin_print_u64(uint64_t v_v, bool v_nl);
void lin_print_f64(double v_v, bool v_nl);
void lin_print_bool(bool v_v, bool v_nl);
void lin_print_char(uint32_t v_v, bool v_nl);
void lin_print_str(lin_T_RtString v_s, bool v_nl);
lin_T_RtMutex * lin_mutex_new_traced(size_t v_valSizeIn, void * v_initVal, int v_valKind, lin_T_RtTypeDesc * v_valDesc);
lin_T_RtMutex * lin_mutex_new(void);
void * lin_mutex_val_ptr(lin_T_RtMutex * v_mPtr);
void lin_mutex_lock(lin_T_RtMutex * v_mPtr);
void lin_mutex_unlock(lin_T_RtMutex * v_mPtr);
lin_T_RtChannel * lin_chan_new_traced(size_t v_elemSizeIn, int64_t v_capIn, int v_elemKind, lin_T_RtTypeDesc * v_elemDesc);
static void lin_fn_NotifyChanWaiters(lin_T_RtChannel * v_chPtr);
bool lin_chan_send_res(lin_T_RtChannel * v_chPtr, void * v_val);
int lin_chan_try_send(lin_T_RtChannel * v_chPtr, void * v_val);
bool lin_chan_recv(lin_T_RtChannel * v_chPtr, void * v_outVal);
int lin_chan_try_recv(lin_T_RtChannel * v_chPtr, void * v_outVal);
void lin_chan_close(lin_T_RtChannel * v_chPtr);
int64_t lin_chan_len(lin_T_RtChannel * v_chPtr);
int64_t lin_chan_cap(lin_T_RtChannel * v_chPtr);
bool lin_chan_is_closed(lin_T_RtChannel * v_chPtr);
static lin_T_RtSelectSignal * lin_fn_EnsureSelectSignal(void);
static void lin_fn_SelectUnlockAll(lin_T_RtChannel * * v_uniqChans, int64_t v_uniqCount);
static int64_t lin_fn_SelectRunWithBufs(lin_T_RtSelectCase * v_casesPtr, int64_t v_count, bool v_hasDefault, bool * v_outOk, lin_T_RtChannel * * v_uniqChans, lin_T_RtChanWaitNode * v_waitNodes);
int64_t lin_chan_select(lin_T_RtSelectCase * v_casesPtr, int64_t v_count, bool v_hasDefault, bool * v_outOk);
static void lin_fn_LinTaskRecoverTramp(void * v_rawTask);
void lin_rt_task_run_and_cleanup(void * v_rawTask);
lin_T_RtTask * lin_task_spawn_traced(lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Unit v_fn, void * v_env, size_t v_resSizeIn, int v_resKind, lin_T_RtTypeDesc * v_resDesc);
void lin_task_join_val(lin_T_RtTask * v_tPtr, void * v_outRes);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern void * lin_plat_try_recover_unwind(char *, int64_t, lin_T_RtGcRootFrame * *, size_t *, size_t *, int *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern _Noreturn void lin_plat_recover_longjmp(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern bool lin_recover_run(lin_CF_CFunc_Fn_RawPtr__CVoid__Unit, void *, lin_T_RtString *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern bool lin_plat_test_active(void);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern _Noreturn void lin_test_fail(lin_T_RtString);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
static lin_T_RtString lin_fn_RtStrLit(char * v_p, int64_t v_len);
static lin_T_RtString lin_fn_RtStrHeap(char * v_p, int64_t v_len);
static bool lin_fn_RtStrEq(lin_T_RtString v_a, lin_T_RtString v_b);
static const int lin_c_ELEM_RAW = ((int)0);
static const int lin_c_ELEM_PTR = ((int)1);
static const int lin_c_ELEM_STR = ((int)2);
static const int lin_c_ELEM_STRUCT = ((int)3);
static _Thread_local lin_Arr_U8_4096 lin_g_gDeferInline = ((lin_Arr_U8_4096){0});
static _Thread_local uint8_t * lin_g_gDeferBuf = ((uint8_t *)NULL);
static _Thread_local size_t lin_g_gDeferCap = ((uint64_t)0ULL);
static _Thread_local size_t lin_g_gDeferUsed = ((uint64_t)0ULL);
static _Thread_local size_t lin_g_gDeferTopOff = ((uint64_t)0ULL);
_Thread_local lin_T_RtGcRootFrame * lin_gc_top_frame = ((lin_T_RtGcRootFrame *)NULL);
static _Thread_local int lin_g_gGcInhibit = ((int)0);
static lin_T_RtGcHeader * lin_g_gGcHead = ((lin_T_RtGcHeader *)NULL);
static size_t lin_g_gGcLiveBytes = ((uint64_t)0ULL);
static size_t lin_g_gGcLiveCount = ((uint64_t)0ULL);
static size_t lin_g_gGcThreshold = (((int64_t)512) * ((int64_t)1024));
static int lin_g_gActiveThreads = ((int)0);
static lin_T_RtTypeDesc lin_g_gRawBytesDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"Bytes"), .f_size = ((size_t)(((int64_t)0))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)NULL) });
static lin_T_RtTypeDesc lin_g_gSbDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"StringBuilder"), .f_size = ((size_t)(((int64_t)sizeof(lin_T_RtStringBuilder)))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_TraceStringBuilder) });
static lin_T_RtTypeDesc lin_g_gListDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"List"), .f_size = ((size_t)(((int64_t)sizeof(lin_T_RtList)))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_TraceList) });
static lin_T_RtTypeDesc lin_g_gMapDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"Map"), .f_size = ((size_t)(((int64_t)sizeof(lin_T_RtMap)))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_TraceMap) });
static lin_T_RtTypeDesc lin_g_gChanDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"Channel"), .f_size = ((size_t)(((int64_t)sizeof(lin_T_RtChannel)))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_TraceChannel) });
static lin_T_RtTypeDesc lin_g_gMutexDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"Mutex"), .f_size = ((size_t)(((int64_t)sizeof(lin_T_RtMutex)))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_TraceMutex) });
static lin_T_RtTypeDesc lin_g_gTaskDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"Task"), .f_size = ((size_t)(((int64_t)sizeof(lin_T_RtTask)))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_TraceTask) });
static int64_t lin_g_gTestTmpSeq = ((int64_t)0);
static void * lin_g_gBenchSink = ((void *)NULL);
static int lin_g_gArgc = ((int)(((int64_t)0)));
static char * * lin_g_gArgv = ((char * *)NULL);
static void * lin_g_gGcSrwLock = ((void *)NULL);
static int64_t lin_g_gQpfFreq = ((int64_t)0);
static uint32_t lin_g_gSavedConsoleCp = ((uint32_t)(((int64_t)0)));
static uint32_t lin_g_gSavedConsoleOutCp = ((uint32_t)(((int64_t)0)));
static bool lin_g_gConsoleCpSaved = false;
static _Thread_local lin_T_RtSelectSignal lin_g_gSelectSignal = ((lin_T_RtSelectSignal){ .f_lock = ((void *)NULL), .f_cond = ((void *)NULL), .f_notified = false, .f_inited = false });
static _Thread_local uint64_t lin_g_gSelectRng = ((uint64_t)0x9E3779B97F4A7C15ULL);


static void lin_fn_TraceStringBuilder(void * v_raw) {
    {
        lin_T_RtStringBuilder v_sb = (*(((lin_T_RtStringBuilder *)(v_raw))));
        lin_fn_GcMarkPtr(((void *)((v_sb).f_data)));
    }
}

static void lin_fn_TraceList(void * v_raw) {
    {
        lin_T_RtList v_l = (*(((lin_T_RtList *)(v_raw))));
        lin_fn_GcMarkPtr((v_l).f_data);
        if (((!((((v_l).f_data) == NULL))) && ((v_l).f_elemKind != lin_c_ELEM_RAW))) {
            uint8_t * v_arr = ((uint8_t *)((v_l).f_data));
            int64_t v_esz = ((int64_t)((v_l).f_elemSize));
            int64_t v_i = ((int64_t)0);
            while ((v_i < (v_l).f_len)) {
                lin_fn_GcMarkElem(((v_arr) + ((v_esz * v_i))), (v_l).f_elemKind, (v_l).f_elemDesc);
                v_i += ((int64_t)1);
            }
        }
    }
}

static void lin_fn_TraceMap(void * v_raw) {
    {
        lin_T_RtMap v_m = (*(((lin_T_RtMap *)(v_raw))));
        lin_fn_GcMarkPtr(((void *)((v_m).f_states)));
        lin_fn_GcMarkPtr(((void *)((v_m).f_keys)));
        lin_fn_GcMarkPtr(((void *)((v_m).f_vals)));
        if (((!((((v_m).f_states) == NULL))) && (((v_m).f_keyKind != lin_c_ELEM_RAW) || ((v_m).f_valKind != lin_c_ELEM_RAW)))) {
            int64_t v_ksz = ((int64_t)((v_m).f_keySize));
            int64_t v_vsz = ((int64_t)((v_m).f_valSize));
            int64_t v_i = ((int64_t)0);
            while ((v_i < (v_m).f_cap)) {
                if (((((v_m).f_states)[v_i]) == ((uint8_t)(((int64_t)1))))) {
                    if (((!((((v_m).f_keys) == NULL))) && ((v_m).f_keyKind != lin_c_ELEM_RAW))) {
                        lin_fn_GcMarkElem((((v_m).f_keys) + ((v_ksz * v_i))), (v_m).f_keyKind, (v_m).f_keyDesc);
                    }
                    if (((!((((v_m).f_vals) == NULL))) && ((v_m).f_valKind != lin_c_ELEM_RAW))) {
                        lin_fn_GcMarkElem((((v_m).f_vals) + ((v_vsz * v_i))), (v_m).f_valKind, (v_m).f_valDesc);
                    }
                }
                v_i += ((int64_t)1);
            }
        }
    }
}

static void lin_fn_TraceChannel(void * v_raw) {
    {
        lin_T_RtChannel v_ch = (*(((lin_T_RtChannel *)(v_raw))));
        lin_fn_GcMarkPtr(((void *)((v_ch).f_buf)));
        if (((!((((v_ch).f_buf) == NULL))) && ((v_ch).f_elemKind != lin_c_ELEM_RAW))) {
            int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
            int64_t v_i = ((int64_t)0);
            while ((v_i < (v_ch).f_count)) {
                int64_t v_idx = ((((v_ch).f_head + v_i)) % ((v_ch).f_cap));
                lin_fn_GcMarkElem((((v_ch).f_buf) + ((v_esz * v_idx))), (v_ch).f_elemKind, (v_ch).f_elemDesc);
                v_i += ((int64_t)1);
            }
        }
    }
}

static void lin_fn_TraceMutex(void * v_raw) {
    {
        lin_T_RtMutex v_m = (*(((lin_T_RtMutex *)(v_raw))));
        lin_fn_GcMarkPtr((v_m).f_val);
        if (((!((((v_m).f_val) == NULL))) && ((v_m).f_valKind != lin_c_ELEM_RAW))) {
            lin_fn_GcMarkElem(((uint8_t *)((v_m).f_val)), (v_m).f_valKind, (v_m).f_valDesc);
        }
    }
}

static void lin_fn_TraceTask(void * v_raw) {
    {
        lin_T_RtTask v_t = (*(((lin_T_RtTask *)(v_raw))));
        lin_fn_GcMarkPtr((v_t).f_env);
        lin_fn_GcMarkPtr((v_t).f_res);
        if (((!((((v_t).f_res) == NULL))) && ((v_t).f_resKind != lin_c_ELEM_RAW))) {
            lin_fn_GcMarkElem(((uint8_t *)((v_t).f_res)), (v_t).f_resKind, (v_t).f_resDesc);
        }
        if ((v_t).f_panicked) {
            lin_gc_mark_str((v_t).f_panicMsg);
        }
    }
}

lin_T_RtList * lin_list_new_traced(size_t v_elemSizeIn, int64_t v_initCapIn, int v_kind, lin_T_RtTypeDesc * v_elemDesc) {
    lin_T_RtList * _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtList * v_lPtr = ((lin_T_RtList *)(lin_fn_GcAllocRaw((&(lin_g_gListDesc)), ((size_t)(((int64_t)sizeof(lin_T_RtList)))))));
        size_t _lin_b2 = {0};
        if ((((int64_t)(v_elemSizeIn)) > ((int64_t)0))) {
            _lin_b2 = v_elemSizeIn;
        } else {
            _lin_b2 = ((size_t)(((int64_t)1)));
        }
        size_t v_esz = _lin_b2;
        int64_t _lin_b3 = {0};
        if ((v_initCapIn > ((int64_t)0))) {
            _lin_b3 = v_initCapIn;
        } else {
            _lin_b3 = ((int64_t)4);
        }
        int64_t v_cap = _lin_b3;
        void * v_data = lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)((((int64_t)(v_esz)) * v_cap))));
        (*(v_lPtr)) = ((lin_T_RtList){ .f_data = v_data, .f_len = ((int64_t)0), .f_cap = v_cap, .f_elemSize = v_esz, .f_elemKind = v_kind, .f_elemDesc = v_elemDesc });
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = v_lPtr;
    }
    lin_T_RtList * _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtList * lin_list_new(size_t v_elemSize, int64_t v_initCap) {
    lin_T_RtList * _lin_ret = lin_list_new_traced(v_elemSize, v_initCap, lin_c_ELEM_RAW, ((lin_T_RtTypeDesc *)NULL));
    return _lin_ret;
}

void lin_list_ensure(lin_T_RtList * v_lPtr, int64_t v_need) {
    {
        lin_T_RtList v_l = (*(v_lPtr));
        if ((v_need <= (v_l).f_cap)) {
            return;
        }
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        int64_t _lin_b1 = {0};
        if (((v_l).f_cap > ((int64_t)0))) {
            _lin_b1 = ((v_l).f_cap * ((int64_t)2));
        } else {
            _lin_b1 = ((int64_t)4);
        }
        int64_t v_ncap = _lin_b1;
        while ((v_ncap < v_need)) {
            v_ncap *= ((int64_t)2);
        }
        int64_t v_esz = ((int64_t)((v_l).f_elemSize));
        void * v_ndata = lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)((v_esz * v_ncap))));
        if ((((v_l).f_len > ((int64_t)0)) && (!((((v_l).f_data) == NULL))))) {
            memcpy(v_ndata, (v_l).f_data, ((size_t)((v_esz * (v_l).f_len))));
        }
        (v_l).f_data = v_ndata;
        (v_l).f_cap = v_ncap;
        (*(v_lPtr)) = v_l;
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
    }
}

void lin_list_check_bounds(int64_t v_idx, int64_t v_len) {
    if (((v_idx < ((int64_t)0)) || (v_idx >= v_len))) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            int64_t v_n = ((int64_t)(snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"index %lld out of bounds (len %lld)"), ((long long)(v_idx)), ((long long)(v_len)))));
            lin_panic(lin_fn_RtStrLit(v_p, v_n));
        }
    }
}

lin_T_RtSlice lin_list_slice(lin_T_RtList * v_lPtr, int64_t v_startIn, int64_t v_endIn) {
    lin_T_RtSlice _lin_b1 = {0};
    {
        lin_T_RtList v_l = (*(v_lPtr));
        int64_t v_start = v_startIn;
        int64_t v_end = v_endIn;
        if ((v_start < ((int64_t)0))) {
            v_start = ((int64_t)0);
        }
        if ((v_end > (v_l).f_len)) {
            v_end = (v_l).f_len;
        }
        if ((v_start > v_end)) {
            v_start = v_end;
        }
        int64_t v_esz = ((int64_t)((v_l).f_elemSize));
        void * v_ptr = ((void *)(((((uint8_t *)((v_l).f_data))) + ((v_esz * v_start)))));
        _lin_b1 = ((lin_T_RtSlice){ .f_data = v_ptr, .f_len = (v_end - v_start) });
    }
    lin_T_RtSlice _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtSlice lin_slice_sub(lin_T_RtSlice v_s, int64_t v_startIn, int64_t v_endIn, size_t v_elemSize) {
    int64_t v_start = v_startIn;
    int64_t v_end = v_endIn;
    if ((v_start < ((int64_t)0))) {
        v_start = ((int64_t)0);
    }
    if ((v_end > (v_s).f_len)) {
        v_end = (v_s).f_len;
    }
    if ((v_start > v_end)) {
        v_start = v_end;
    }
    lin_T_RtSlice _lin_b1 = {0};
    {
        void * v_ptr = ((void *)(((((uint8_t *)((v_s).f_data))) + ((((int64_t)(v_elemSize)) * v_start)))));
        _lin_b1 = ((lin_T_RtSlice){ .f_data = v_ptr, .f_len = (v_end - v_start) });
    }
    lin_T_RtSlice _lin_ret = _lin_b1;
    return _lin_ret;
}

uint64_t lin_hash_i64(void * v_key) {
    uint64_t _lin_b1 = {0};
    {
        uint64_t v_x = ((uint64_t)0ULL);
        memcpy(((void *)((&(v_x)))), v_key, ((size_t)(((int64_t)sizeof(int64_t)))));
        v_x = (v_x ^ (v_x >> ((int64_t)33)));
        v_x = (v_x * ((uint64_t)0xff51afd7ed558ccdULL));
        v_x = (v_x ^ (v_x >> ((int64_t)33)));
        _lin_b1 = v_x;
    }
    uint64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_eq_i64_ptr(void * v_a, void * v_b) {
    bool _lin_b1 = {0};
    {
        int64_t v_x = ((int64_t)0);
        int64_t v_y = ((int64_t)0);
        memcpy(((void *)((&(v_x)))), v_a, ((size_t)(((int64_t)sizeof(int64_t)))));
        memcpy(((void *)((&(v_y)))), v_b, ((size_t)(((int64_t)sizeof(int64_t)))));
        _lin_b1 = (v_x == v_y);
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

uint64_t lin_hash_str(void * v_key) {
    uint64_t _lin_b1 = {0};
    {
        lin_T_RtString * v_s = ((lin_T_RtString *)(v_key));
        uint64_t v_h = ((uint64_t)14695981039346656037ULL);
        uint8_t * v_p = ((uint8_t *)((v_s)->f_data));
        int64_t v_n = (v_s)->f_len;
        int64_t v_i = ((int64_t)0);
        while ((v_i < v_n)) {
            v_h = (v_h ^ ((uint64_t)(((v_p)[v_i]))));
            v_h = (v_h * ((uint64_t)1099511628211ULL));
            v_i += ((int64_t)1);
        }
        _lin_b1 = v_h;
    }
    uint64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_eq_str_ptr(void * v_a, void * v_b) {
    bool _lin_b1 = {0};
    {
        lin_T_RtString * v_x = ((lin_T_RtString *)(v_a));
        lin_T_RtString * v_y = ((lin_T_RtString *)(v_b));
        if (((v_x)->f_len != (v_y)->f_len)) {
            bool _lin_ret = false;
            return _lin_ret;
        }
        if ((((v_x)->f_len == ((int64_t)0)) || (((int64_t)(uintptr_t)((v_x)->f_data)) == ((int64_t)(uintptr_t)((v_y)->f_data))))) {
            bool _lin_ret = true;
            return _lin_ret;
        }
        uint8_t * v_px = ((uint8_t *)((v_x)->f_data));
        uint8_t * v_py = ((uint8_t *)((v_y)->f_data));
        int64_t v_i = ((int64_t)0);
        while ((v_i < (v_x)->f_len)) {
            if ((((v_px)[v_i]) != ((v_py)[v_i]))) {
                bool _lin_ret = false;
                return _lin_ret;
            }
            v_i += ((int64_t)1);
        }
        _lin_b1 = true;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtMap * lin_map_new_traced2(size_t v_keySizeIn, size_t v_valSize, lin_CF_CFunc_Fn_RawPtr__CVoid__U64 v_hashFn, lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool v_eqFn, int v_keyKind, lin_T_RtTypeDesc * v_keyDesc, int v_valKind, lin_T_RtTypeDesc * v_valDesc) {
    lin_T_RtMap * _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtMap * v_mPtr = ((lin_T_RtMap *)(lin_fn_GcAllocRaw((&(lin_g_gMapDesc)), ((size_t)(((int64_t)sizeof(lin_T_RtMap)))))));
        size_t _lin_b2 = {0};
        if ((((int64_t)(v_keySizeIn)) > ((int64_t)0))) {
            _lin_b2 = v_keySizeIn;
        } else {
            _lin_b2 = ((size_t)(((int64_t)1)));
        }
        size_t v_ksz = _lin_b2;
        (*(v_mPtr)) = ((lin_T_RtMap){ .f_states = ((uint8_t *)NULL), .f_keys = ((uint8_t *)NULL), .f_vals = ((uint8_t *)NULL), .f_len = ((int64_t)0), .f_cap = ((int64_t)0), .f_keySize = v_ksz, .f_valSize = v_valSize, .f_hash = v_hashFn, .f_eq = v_eqFn, .f_keyKind = v_keyKind, .f_keyDesc = v_keyDesc, .f_valKind = v_valKind, .f_valDesc = v_valDesc });
        lin_fn_MapAllocBuckets(v_mPtr, ((int64_t)16));
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = v_mPtr;
    }
    lin_T_RtMap * _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtMap * lin_map_new_traced(size_t v_keySizeIn, size_t v_valSize, lin_CF_CFunc_Fn_RawPtr__CVoid__U64 v_hashFn, lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool v_eqFn, int v_keyKind, int v_valKind, lin_T_RtTypeDesc * v_valDesc) {
    lin_T_RtMap * _lin_ret = lin_map_new_traced2(v_keySizeIn, v_valSize, v_hashFn, v_eqFn, v_keyKind, ((lin_T_RtTypeDesc *)NULL), v_valKind, v_valDesc);
    return _lin_ret;
}

lin_T_RtMap * lin_map_new(size_t v_keySize, size_t v_valSize, lin_CF_CFunc_Fn_RawPtr__CVoid__U64 v_hashFn, lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool v_eqFn) {
    lin_T_RtMap * _lin_ret = lin_map_new_traced(v_keySize, v_valSize, v_hashFn, v_eqFn, lin_c_ELEM_RAW, lin_c_ELEM_RAW, ((lin_T_RtTypeDesc *)NULL));
    return _lin_ret;
}

void lin_map_set(lin_T_RtMap * v_mPtr, void * v_key, void * v_val) {
    {
        lin_T_RtMap v_m = (*(v_mPtr));
        if (((((v_m).f_len + ((int64_t)1)) * ((int64_t)10)) >= ((v_m).f_cap * ((int64_t)7)))) {
            lin_fn_MapRehash(v_mPtr, ((v_m).f_cap * ((int64_t)2)));
            v_m = (*(v_mPtr));
        }
        uint64_t v_mask = ((uint64_t)(((v_m).f_cap - ((int64_t)1))));
        uint64_t v_idx = (((v_m).f_hash)(v_key) & v_mask);
        int64_t v_ksz = ((int64_t)((v_m).f_keySize));
        int64_t v_vsz = ((int64_t)((v_m).f_valSize));
        int64_t v_firstTomb = (-((int64_t)1));
        int64_t v_step = ((int64_t)0);
        while ((v_step < (v_m).f_cap)) {
            int64_t v_slot = ((int64_t)(((v_idx + ((uint64_t)(v_step))) & v_mask)));
            uint8_t v_st = (((v_m).f_states)[v_slot]);
            if ((v_st == ((uint8_t)(((int64_t)0))))) {
                int64_t _lin_b1 = {0};
                if ((v_firstTomb >= ((int64_t)0))) {
                    _lin_b1 = v_firstTomb;
                } else {
                    _lin_b1 = v_slot;
                }
                int64_t v_dst = _lin_b1;
                (((v_m).f_states)[v_dst]) = ((uint8_t)(((int64_t)1)));
                memcpy(((void *)((((v_m).f_keys) + ((v_ksz * v_dst))))), v_key, (v_m).f_keySize);
                if (((v_vsz == ((int64_t)8)) && (!(((v_val) == NULL))))) {
                    (*(((int64_t *)((((v_m).f_vals) + ((((int64_t)8) * v_dst))))))) = (*(((int64_t *)(v_val))));
                } else {
                    if (((v_vsz > ((int64_t)0)) && (!(((v_val) == NULL))))) {
                        memcpy(((void *)((((v_m).f_vals) + ((v_vsz * v_dst))))), v_val, (v_m).f_valSize);
                    }
                }
                (v_m).f_len += ((int64_t)1);
                (*(v_mPtr)) = v_m;
                return;
            }
            if ((v_st == ((uint8_t)(((int64_t)2))))) {
                if ((v_firstTomb < ((int64_t)0))) {
                    v_firstTomb = v_slot;
                }
                v_step += ((int64_t)1);
                continue;
            }
            if (((v_m).f_eq)(((void *)((((v_m).f_keys) + ((v_ksz * v_slot))))), v_key)) {
                if (((v_vsz == ((int64_t)8)) && (!(((v_val) == NULL))))) {
                    (*(((int64_t *)((((v_m).f_vals) + ((((int64_t)8) * v_slot))))))) = (*(((int64_t *)(v_val))));
                } else {
                    if (((v_vsz > ((int64_t)0)) && (!(((v_val) == NULL))))) {
                        memcpy(((void *)((((v_m).f_vals) + ((v_vsz * v_slot))))), v_val, (v_m).f_valSize);
                    }
                }
                return;
            }
            v_step += ((int64_t)1);
        }
        if ((v_firstTomb >= ((int64_t)0))) {
            (((v_m).f_states)[v_firstTomb]) = ((uint8_t)(((int64_t)1)));
            memcpy(((void *)((((v_m).f_keys) + ((v_ksz * v_firstTomb))))), v_key, (v_m).f_keySize);
            if (((v_vsz > ((int64_t)0)) && (!(((v_val) == NULL))))) {
                memcpy(((void *)((((v_m).f_vals) + ((v_vsz * v_firstTomb))))), v_val, (v_m).f_valSize);
            }
            (v_m).f_len += ((int64_t)1);
            (*(v_mPtr)) = v_m;
            lin_fn_MapRehash(v_mPtr, (v_m).f_cap);
        }
    }
}

bool lin_map_get(lin_T_RtMap * v_mPtr, void * v_key, void * v_outVal) {
    int64_t v_slot = lin_fn_MapFind(v_mPtr, v_key);
    if ((v_slot < ((int64_t)0))) {
        bool _lin_ret = false;
        return _lin_ret;
    }
    bool _lin_b1 = {0};
    {
        lin_T_RtMap v_m = (*(v_mPtr));
        int64_t v_vsz = ((int64_t)((v_m).f_valSize));
        if (((v_vsz == ((int64_t)8)) && (!(((v_outVal) == NULL))))) {
            (*(((int64_t *)(v_outVal)))) = (*(((int64_t *)((((v_m).f_vals) + ((((int64_t)8) * v_slot)))))));
        } else {
            if (((v_vsz > ((int64_t)0)) && (!(((v_outVal) == NULL))))) {
                memcpy(v_outVal, ((void *)((((v_m).f_vals) + ((v_vsz * v_slot))))), (v_m).f_valSize);
            }
        }
        _lin_b1 = true;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_map_has(lin_T_RtMap * v_mPtr, void * v_key) {
    bool _lin_ret = (lin_fn_MapFind(v_mPtr, v_key) >= ((int64_t)0));
    return _lin_ret;
}

bool lin_map_delete(lin_T_RtMap * v_mPtr, void * v_key) {
    int64_t v_slot = lin_fn_MapFind(v_mPtr, v_key);
    if ((v_slot < ((int64_t)0))) {
        bool _lin_ret = false;
        return _lin_ret;
    }
    bool _lin_b1 = {0};
    {
        lin_T_RtMap v_m = (*(v_mPtr));
        (((v_m).f_states)[v_slot]) = ((uint8_t)(((int64_t)2)));
        (v_m).f_len -= ((int64_t)1);
        (*(v_mPtr)) = v_m;
        _lin_b1 = true;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

int64_t lin_map_len(lin_T_RtMap * v_mPtr) {
    int64_t _lin_ret = (v_mPtr)->f_len;
    return _lin_ret;
}

int64_t lin_map_cap(lin_T_RtMap * v_mPtr) {
    int64_t _lin_ret = (v_mPtr)->f_cap;
    return _lin_ret;
}

bool lin_map_entry_at(lin_T_RtMap * v_mPtr, int64_t v_idx, void * v_outKey, void * v_outVal) {
    bool _lin_b1 = {0};
    {
        lin_T_RtMap v_m = (*(v_mPtr));
        if (((v_idx < ((int64_t)0)) || (v_idx >= (v_m).f_cap))) {
            bool _lin_ret = false;
            return _lin_ret;
        }
        if (((((v_m).f_states)[v_idx]) != ((uint8_t)(((int64_t)1))))) {
            bool _lin_ret = false;
            return _lin_ret;
        }
        int64_t v_ksz = ((int64_t)((v_m).f_keySize));
        int64_t v_vsz = ((int64_t)((v_m).f_valSize));
        if (((v_ksz > ((int64_t)0)) && (!(((v_outKey) == NULL))))) {
            memcpy(v_outKey, ((void *)((((v_m).f_keys) + ((v_ksz * v_idx))))), (v_m).f_keySize);
        }
        if (((v_vsz > ((int64_t)0)) && (!(((v_outVal) == NULL))))) {
            memcpy(v_outVal, ((void *)((((v_m).f_vals) + ((v_vsz * v_idx))))), (v_m).f_valSize);
        }
        _lin_b1 = true;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

size_t lin_defer_mark(void) {
    size_t _lin_ret = lin_g_gDeferTopOff;
    return _lin_ret;
}

void lin_defer_push(lin_CF_CFunc_Fn_RawPtr__CVoid__Unit v_fn, lin_CF_CFunc_Fn_RawPtr__CVoid__Unit v_trace, void * v_env, size_t v_envSize) {
    {
        if (((lin_g_gDeferBuf) == NULL)) {
            lin_g_gDeferBuf = ((uint8_t *)((lin_g_gDeferInline).data));
            lin_g_gDeferCap = ((size_t)(((int64_t)4096)));
            lin_g_gDeferUsed = ((size_t)(((int64_t)16)));
            lin_g_gDeferTopOff = ((size_t)(((int64_t)0)));
        } else {
            if ((((int64_t)(lin_g_gDeferUsed)) < ((int64_t)16))) {
                lin_g_gDeferUsed = ((size_t)(((int64_t)16)));
            }
        }
        int64_t v_esz = ((int64_t)(v_envSize));
        int64_t v_alignedEnv = ((((v_esz + ((int64_t)15))) / (((int64_t)16))) * ((int64_t)16));
        int64_t v_entrySize = ((int64_t)sizeof(lin_T_RtDeferEntry));
        int64_t v_stride = (v_entrySize + v_alignedEnv);
        int64_t v_usedI = ((int64_t)(lin_g_gDeferUsed));
        int64_t v_capI = ((int64_t)(lin_g_gDeferCap));
        if (((v_usedI + v_stride) > v_capI)) {
            int64_t v_ncap = (v_capI * ((int64_t)2));
            while ((v_ncap < (v_usedI + v_stride))) {
                v_ncap *= ((int64_t)2);
            }
            uint8_t * v_inlinePtr = ((uint8_t *)((lin_g_gDeferInline).data));
            if ((((int64_t)(uintptr_t)(lin_g_gDeferBuf)) == ((int64_t)(uintptr_t)(v_inlinePtr)))) {
                uint8_t * v_nbuf = ((uint8_t *)(calloc(((size_t)(((int64_t)1))), ((size_t)(v_ncap)))));
                if (((v_nbuf) == NULL)) {
                    char * v_errMsg = ((char *)"lin runtime: out of defer stack memory\n");
                    lin_plat_write_stderr(v_errMsg, ((int64_t)(strlen(v_errMsg))), false);
                    abort();
                }
                memcpy(((void *)(v_nbuf)), ((void *)(v_inlinePtr)), lin_g_gDeferUsed);
                lin_g_gDeferBuf = v_nbuf;
            } else {
                uint8_t * v_nbuf = ((uint8_t *)(realloc(((void *)(lin_g_gDeferBuf)), ((size_t)(v_ncap)))));
                if (((v_nbuf) == NULL)) {
                    char * v_errMsg = ((char *)"lin runtime: out of defer stack memory\n");
                    lin_plat_write_stderr(v_errMsg, ((int64_t)(strlen(v_errMsg))), false);
                    abort();
                }
                lin_g_gDeferBuf = v_nbuf;
            }
            lin_g_gDeferCap = ((size_t)(v_ncap));
        }
        size_t v_off = lin_g_gDeferUsed;
        lin_T_RtDeferEntry * v_entryPtr = ((lin_T_RtDeferEntry *)(((lin_g_gDeferBuf) + (((int64_t)(v_off))))));
        (*(v_entryPtr)) = ((lin_T_RtDeferEntry){ .f_fn = v_fn, .f_trace = v_trace, .f_prevTopOff = lin_g_gDeferTopOff, .f_prevUsed = v_off, .f_envSize = v_envSize, .f_pad = ((size_t)(((int64_t)0))) });
        if (((!(((v_env) == NULL))) && (v_esz > ((int64_t)0)))) {
            void * v_dstEnv = ((void *)(((v_entryPtr) + (((int64_t)1)))));
            memcpy(v_dstEnv, v_env, v_envSize);
        }
        lin_g_gDeferTopOff = v_off;
        lin_g_gDeferUsed = ((size_t)((v_usedI + v_stride)));
    }
}

void lin_defer_run_until(size_t v_mark) {
    {
        while (((((int64_t)(lin_g_gDeferTopOff)) != ((int64_t)(v_mark))) && (((int64_t)(lin_g_gDeferTopOff)) != ((int64_t)0)))) {
            size_t v_off = lin_g_gDeferTopOff;
            lin_T_RtDeferEntry v_cur = (*(((lin_T_RtDeferEntry *)(((lin_g_gDeferBuf) + (((int64_t)(v_off))))))));
            void * _lin_b1 = {0};
            if ((((int64_t)((v_cur).f_envSize)) > ((int64_t)0))) {
                _lin_b1 = ((void *)(((((lin_g_gDeferBuf) + (((int64_t)(v_off))))) + (((int64_t)sizeof(lin_T_RtDeferEntry))))));
            } else {
                _lin_b1 = ((void *)NULL);
            }
            void * v_envPtr = _lin_b1;
            lin_g_gDeferTopOff = (v_cur).f_prevTopOff;
            if ((!((((v_cur).f_fn) == NULL)))) {
                ((v_cur).f_fn)(v_envPtr);
            }
            if ((((int64_t)(lin_g_gDeferTopOff)) == ((int64_t)((v_cur).f_prevTopOff)))) {
                lin_g_gDeferUsed = (v_cur).f_prevUsed;
            }
        }
    }
}

size_t lin_rt_defer_used(void) {
    size_t _lin_ret = lin_g_gDeferUsed;
    return _lin_ret;
}

void lin_rt_defer_restore(size_t v_topOff, size_t v_used) {
    {
        lin_g_gDeferTopOff = v_topOff;
        if ((!(((lin_g_gDeferBuf) == NULL)))) {
            size_t _lin_b1 = {0};
            if ((((int64_t)(v_used)) >= ((int64_t)16))) {
                _lin_b1 = v_used;
            } else {
                _lin_b1 = ((size_t)(((int64_t)16)));
            }
            lin_g_gDeferUsed = _lin_b1;
        }
    }
}

void lin_gc_mark(void * v_payload) {
    lin_fn_GcMarkPtr(v_payload);
}

void lin_gc_mark_str(lin_T_RtString v_s) {
    {
        if ((((v_s).f_heap != ((uint8_t)(((int64_t)0)))) && (!((((v_s).f_data) == NULL))))) {
            lin_fn_GcMarkPtr(((void *)((v_s).f_data)));
        }
    }
}

void lin_gc_trace_str(void * v_raw) {
    {
        lin_gc_mark_str((*(((lin_T_RtString *)(v_raw)))));
    }
}

void lin_gc_collect(void) {
    {
        lin_plat_gc_lock();
        if ((((int64_t)(lin_g_gActiveThreads)) == ((int64_t)0))) {
            lin_fn_GcCollectLocked();
        }
        lin_plat_gc_unlock();
    }
}

void * lin_gc_alloc(lin_T_RtTypeDesc * v_desc) {
    void * _lin_b1 = {0};
    {
        int64_t _lin_b2 = {0};
        if ((!(((v_desc) == NULL)))) {
            _lin_b2 = ((int64_t)((v_desc)->f_size));
        } else {
            _lin_b2 = ((int64_t)0);
        }
        int64_t v_sz = _lin_b2;
        if ((v_sz == ((int64_t)0))) {
            v_sz = ((int64_t)1);
        }
        _lin_b1 = lin_fn_GcAllocRaw(v_desc, ((size_t)(v_sz)));
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_gc_shutdown(void) {
    {
        lin_T_RtGcHeader * v_cur = lin_g_gGcHead;
        while ((!(((v_cur) == NULL)))) {
            lin_T_RtGcHeader * v_next = (v_cur)->f_next;
            free(((void *)(v_cur)));
            v_cur = v_next;
        }
        lin_g_gGcHead = ((lin_T_RtGcHeader *)NULL);
        lin_g_gGcLiveBytes = ((size_t)(((int64_t)0)));
        lin_g_gGcLiveCount = ((size_t)(((int64_t)0)));
        lin_fn_DeferCleanupThread();
    }
}

size_t lin_gc_live_objects(void) {
    size_t _lin_ret = lin_g_gGcLiveCount;
    return _lin_ret;
}

int lin_rt_gc_inhibit_get(void) {
    int _lin_ret = lin_g_gGcInhibit;
    return _lin_ret;
}

void lin_rt_gc_inhibit_set(int v_v) {
    {
        lin_g_gGcInhibit = v_v;
    }
}

void * lin_rt_gc_alloc_bytes(size_t v_sz) {
    void * _lin_ret = lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), v_sz);
    return _lin_ret;
}

_Noreturn void lin_os_exit(int64_t v_code) {
    lin_gc_shutdown();
    exit(((int)(v_code)));
}

_Noreturn void lin_panic(lin_T_RtString v_msg) {
    {
        lin_T_RtGcRootFrame * v_savedTop = ((lin_T_RtGcRootFrame *)NULL);
        size_t v_savedDeferTop = ((size_t)(((int64_t)0)));
        size_t v_savedDeferUsed = ((size_t)(((int64_t)0)));
        int v_savedInhibit = ((int)(((int64_t)0)));
        void * v_rf = lin_plat_try_recover_unwind((v_msg).f_data, (v_msg).f_len, (&(v_savedTop)), (&(v_savedDeferTop)), (&(v_savedDeferUsed)), (&(v_savedInhibit)));
        if ((!(((v_rf) == NULL)))) {
            lin_defer_run_until(v_savedDeferTop);
            lin_rt_defer_restore(v_savedDeferTop, v_savedDeferUsed);
            lin_gc_top_frame = v_savedTop;
            lin_g_gGcInhibit = v_savedInhibit;
            lin_plat_recover_longjmp(v_rf);
        }
        if (lin_plat_test_active()) {
            lin_test_fail(v_msg);
        }
        lin_defer_run_until(((size_t)(((int64_t)0))));
        lin_plat_write_panic((v_msg).f_data, (v_msg).f_len);
        lin_gc_shutdown();
        exit(((int)(((int64_t)1))));
    }
}

void lin_assert(bool v_cond, lin_T_RtString v_msg) {
    if ((!(v_cond))) {
        lin_test_fail(v_msg);
    }
}

void lin_assert_eq_i64(int64_t v_actual, int64_t v_expected) {
    if ((v_actual != v_expected)) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"AssertEq failed: actual=%lld, expected=%lld"), ((long long)(v_actual)), ((long long)(v_expected)));
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_eq_f64(double v_actual, double v_expected) {
    if ((v_actual != v_expected)) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"AssertEq failed: actual=%g, expected=%g"), v_actual, v_expected);
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_eq_bool(bool v_actual, bool v_expected) {
    if ((v_actual != v_expected)) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            char * _lin_b1 = {0};
            if (v_actual) {
                _lin_b1 = ((char *)"true");
            } else {
                _lin_b1 = ((char *)"false");
            }
            char * v_astr = _lin_b1;
            char * _lin_b2 = {0};
            if (v_expected) {
                _lin_b2 = ((char *)"true");
            } else {
                _lin_b2 = ((char *)"false");
            }
            char * v_estr = _lin_b2;
            snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"AssertEq failed: actual=%s, expected=%s"), v_astr, v_estr);
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_eq_str(lin_T_RtString v_actual, lin_T_RtString v_expected) {
    if ((!(lin_fn_RtStrEq(v_actual, v_expected)))) {
        {
            lin_Arr_CChar_512 v_buf = ((lin_Arr_CChar_512){0});
            char * v_p = ((char *)((v_buf).data));
            int _lin_b1 = {0};
            if (((v_actual).f_len > ((int64_t)180))) {
                _lin_b1 = ((int)(((int64_t)180)));
            } else {
                _lin_b1 = ((int)((v_actual).f_len));
            }
            int v_alen = _lin_b1;
            int _lin_b2 = {0};
            if (((v_expected).f_len > ((int64_t)180))) {
                _lin_b2 = ((int)(((int64_t)180)));
            } else {
                _lin_b2 = ((int)((v_expected).f_len));
            }
            int v_elen = _lin_b2;
            char * _lin_b3 = {0};
            if ((!((((v_actual).f_data) == NULL)))) {
                _lin_b3 = (v_actual).f_data;
            } else {
                _lin_b3 = ((char *)"");
            }
            char * v_ap = _lin_b3;
            char * _lin_b4 = {0};
            if ((!((((v_expected).f_data) == NULL)))) {
                _lin_b4 = (v_expected).f_data;
            } else {
                _lin_b4 = ((char *)"");
            }
            char * v_ep = _lin_b4;
            snprintf(v_p, ((size_t)(((int64_t)512))), ((char *)"AssertEq failed: actual=\"%.*s\", expected=\"%.*s\""), v_alen, v_ap, v_elen, v_ep);
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_ne_i64(int64_t v_actual, int64_t v_expected) {
    if ((v_actual == v_expected)) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"AssertNe failed: both equal %lld"), ((long long)(v_actual)));
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_ne_f64(double v_actual, double v_expected) {
    if ((v_actual == v_expected)) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"AssertNe failed: both equal %g"), v_actual);
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_ne_bool(bool v_actual, bool v_expected) {
    if ((v_actual == v_expected)) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            char * _lin_b1 = {0};
            if (v_actual) {
                _lin_b1 = ((char *)"true");
            } else {
                _lin_b1 = ((char *)"false");
            }
            char * v_astr = _lin_b1;
            snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"AssertNe failed: both equal %s"), v_astr);
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_ne_str(lin_T_RtString v_actual, lin_T_RtString v_expected) {
    if (lin_fn_RtStrEq(v_actual, v_expected)) {
        {
            lin_Arr_CChar_512 v_buf = ((lin_Arr_CChar_512){0});
            char * v_p = ((char *)((v_buf).data));
            int _lin_b1 = {0};
            if (((v_actual).f_len > ((int64_t)200))) {
                _lin_b1 = ((int)(((int64_t)200)));
            } else {
                _lin_b1 = ((int)((v_actual).f_len));
            }
            int v_alen = _lin_b1;
            char * _lin_b2 = {0};
            if ((!((((v_actual).f_data) == NULL)))) {
                _lin_b2 = (v_actual).f_data;
            } else {
                _lin_b2 = ((char *)"");
            }
            char * v_ap = _lin_b2;
            snprintf(v_p, ((size_t)(((int64_t)512))), ((char *)"AssertNe failed: both equal \"%.*s\""), v_alen, v_ap);
            lin_fn_TestFailCstr(v_p);
        }
    }
}

lin_T_RtString lin_test_temp_dir(lin_T_RtString v_testName) {
    lin_T_RtString _lin_b1 = {0};
    {
        if (((v_testName).f_len < ((int64_t)0))) {
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        lin_g_gTestTmpSeq += ((int64_t)1);
        lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
        char * v_p = ((char *)((v_buf).data));
        int64_t v_len = ((int64_t)(snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)".lin/tmp/t_%lld"), ((long long)(lin_g_gTestTmpSeq)))));
        char * v_heap = lin_fn_GcAllocRawBytes((v_len + ((int64_t)1)));
        memcpy(((void *)(v_heap)), ((void *)(v_p)), ((size_t)((v_len + ((int64_t)1)))));
        lin_T_RtString v_dir = lin_fn_RtStrHeap(v_heap, v_len);
        lin_os_mkdir_all(v_dir);
        _lin_b1 = v_dir;
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_bench_keep(void * v_p) {
    {
        lin_g_gBenchSink = v_p;
        __asm__ volatile("" : : : "memory");
        (void)0;
    }
}

void lin_plat_gc_lock(void) {
    AcquireSRWLockExclusive(((void *)((&(lin_g_gGcSrwLock)))));
}

void lin_plat_gc_unlock(void) {
    ReleaseSRWLockExclusive(((void *)((&(lin_g_gGcSrwLock)))));
}

void lin_plat_write_stdout(char * v_data, int64_t v_len, bool v_nl) {
    lin_fn_WinWriteHandleRaw(((int)((-(((int64_t)11))))), v_data, v_len, v_nl);
}

void lin_plat_write_stderr(char * v_data, int64_t v_len, bool v_nl) {
    lin_fn_WinWriteHandleRaw(((int)((-(((int64_t)12))))), v_data, v_len, v_nl);
}

void lin_plat_write_panic(char * v_data, int64_t v_len) {
    {
        char * v_prefix = ((char *)"panic: ");
        lin_plat_write_stderr(v_prefix, ((int64_t)7), false);
        lin_plat_write_stderr(v_data, v_len, true);
    }
}

void lin_plat_flush_stdout(void) {
    {
        fflush(((void *)NULL));
    }
}

void lin_os_write_stdout(lin_T_RtString v_s) {
    {
        lin_plat_write_stdout((v_s).f_data, (v_s).f_len, false);
        fflush(((void *)NULL));
    }
}

lin_T_RtString lin_os_read_stdin_line(void) {
    lin_T_RtString _lin_b1 = {0};
    {
        int64_t v_cap = ((int64_t)128);
        int64_t v_len = ((int64_t)0);
        uint8_t * v_buf = ((uint8_t *)(calloc(((size_t)(((int64_t)1))), ((size_t)(v_cap)))));
        if (((v_buf) == NULL)) {
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        uint8_t v_b = ((uint8_t)(((int64_t)0)));
        while (lin_fn_PlatReadStdinByte((&(v_b)))) {
            if (((v_len + ((int64_t)1)) >= v_cap)) {
                int64_t v_ncap = (v_cap * ((int64_t)2));
                uint8_t * v_nbuf = ((uint8_t *)(realloc(((void *)(v_buf)), ((size_t)(v_ncap)))));
                if (((v_nbuf) == NULL)) {
                    break;
                }
                v_buf = v_nbuf;
                v_cap = v_ncap;
            }
            ((v_buf)[v_len]) = v_b;
            v_len += ((int64_t)1);
            if ((v_b == ((uint8_t)(((int64_t)10))))) {
                break;
            }
        }
        lin_T_RtString v_out = lin_str_from_bytes(v_buf, v_len);
        free(((void *)(v_buf)));
        _lin_b1 = v_out;
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_os_read_stdin_bytes(int64_t v_n) {
    if ((v_n <= ((int64_t)0))) {
        lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
        return _lin_ret;
    }
    lin_T_RtString _lin_b1 = {0};
    {
        fflush(((void *)NULL));
        uint8_t * v_buf = ((uint8_t *)(calloc(((size_t)(((int64_t)1))), ((size_t)(v_n)))));
        if (((v_buf) == NULL)) {
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        int64_t v_got = lin_fn_PlatReadStdinExact(v_buf, v_n);
        lin_T_RtString v_out = lin_str_from_bytes(v_buf, v_got);
        free(((void *)(v_buf)));
        _lin_b1 = v_out;
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_set_args(int v_argc, char * * v_argv) {
    {
        lin_g_gArgc = v_argc;
        lin_g_gArgv = v_argv;
    }
    lin_fn_PlatInitConsoleUtf8();
}

lin_T_RtList * lin_os_args(void) {
    lin_T_RtList * _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        int64_t _lin_b2 = {0};
        if ((((int64_t)(lin_g_gArgc)) > ((int64_t)0))) {
            _lin_b2 = ((int64_t)(lin_g_gArgc));
        } else {
            _lin_b2 = ((int64_t)1);
        }
        int64_t v_cap = _lin_b2;
        lin_T_RtList * v_out = lin_list_new_traced(((size_t)(((int64_t)sizeof(lin_T_RtString)))), v_cap, lin_c_ELEM_STR, ((lin_T_RtTypeDesc *)NULL));
        int64_t v_i = ((int64_t)0);
        while ((v_i < ((int64_t)(lin_g_gArgc)))) {
            char * v_argPtr = ((lin_g_gArgv)[v_i]);
            lin_T_RtString v_s = lin_str_from_cstr(((uint8_t *)(v_argPtr)));
            lin_fn_ListPushRtString(v_out, v_s);
            v_i += ((int64_t)1);
        }
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = v_out;
    }
    lin_T_RtList * _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_os_env(lin_T_RtString v_name) {
    lin_T_RtString _lin_b1 = {0};
    {
        uint8_t * v_cname = lin_str_to_cstr(v_name);
        char * v_val = getenv(((char *)(v_cname)));
        free(((void *)(v_cname)));
        _lin_b1 = lin_str_from_cstr(((uint8_t *)(v_val)));
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_os_read_file(lin_T_RtString v_path) {
    lin_T_RtString _lin_b1 = {0};
    {
        uint8_t * v_cpath = lin_str_to_cstr(v_path);
        void * v_fp = fopen(((char *)(v_cpath)), ((char *)"rb"));
        free(((void *)(v_cpath)));
        if (((v_fp) == NULL)) {
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        fseek(v_fp, ((long)(((int64_t)0))), ((int)(((int64_t)2))));
        int64_t v_sz = ((int64_t)(ftell(v_fp)));
        fseek(v_fp, ((long)(((int64_t)0))), ((int)(((int64_t)0))));
        if ((v_sz <= ((int64_t)0))) {
            fclose(v_fp);
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        uint8_t * v_tmp = ((uint8_t *)(calloc(((size_t)(((int64_t)1))), ((size_t)(v_sz)))));
        if (((v_tmp) == NULL)) {
            fclose(v_fp);
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        int64_t v_n = ((int64_t)(fread(((void *)(v_tmp)), ((size_t)(((int64_t)1))), ((size_t)(v_sz)), v_fp)));
        fclose(v_fp);
        lin_T_RtString v_out = lin_str_from_bytes(v_tmp, v_n);
        free(((void *)(v_tmp)));
        _lin_b1 = v_out;
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_os_write_file(lin_T_RtString v_path, lin_T_RtString v_content) {
    bool _lin_b1 = {0};
    {
        uint8_t * v_cpath = lin_str_to_cstr(v_path);
        void * v_fp = fopen(((char *)(v_cpath)), ((char *)"wb"));
        free(((void *)(v_cpath)));
        if (((v_fp) == NULL)) {
            bool _lin_ret = false;
            return _lin_ret;
        }
        bool v_ok = true;
        if ((((v_content).f_len > ((int64_t)0)) && (!((((v_content).f_data) == NULL))))) {
            int64_t v_n = ((int64_t)(fwrite(((void *)((v_content).f_data)), ((size_t)(((int64_t)1))), ((size_t)((v_content).f_len)), v_fp)));
            v_ok = (v_n == (v_content).f_len);
        }
        fclose(v_fp);
        _lin_b1 = v_ok;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

void * lin_fs_open(lin_T_RtString v_path, lin_T_RtString v_mode) {
    void * _lin_b1 = {0};
    {
        uint8_t * v_cpath = lin_str_to_cstr(v_path);
        uint8_t * v_cmode = lin_str_to_cstr(v_mode);
        void * v_fp = fopen(((char *)(v_cpath)), ((char *)(v_cmode)));
        free(((void *)(v_cpath)));
        free(((void *)(v_cmode)));
        _lin_b1 = v_fp;
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

int64_t lin_fs_write(void * v_fp, lin_T_RtString v_content) {
    if (((v_fp) == NULL)) {
        int64_t _lin_ret = (-((int64_t)1));
        return _lin_ret;
    }
    if ((((v_content).f_len <= ((int64_t)0)) || (((v_content).f_data) == NULL))) {
        int64_t _lin_ret = ((int64_t)0);
        return _lin_ret;
    }
    int64_t _lin_b1 = {0};
    {
        _lin_b1 = ((int64_t)(fwrite(((void *)((v_content).f_data)), ((size_t)(((int64_t)1))), ((size_t)((v_content).f_len)), v_fp)));
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_fs_read_chunk(void * v_fp, int64_t v_cap) {
    if ((((v_fp) == NULL) || (v_cap <= ((int64_t)0)))) {
        lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
        return _lin_ret;
    }
    lin_T_RtString _lin_b1 = {0};
    {
        uint8_t * v_buf = ((uint8_t *)(calloc(((size_t)(((int64_t)1))), ((size_t)(v_cap)))));
        if (((v_buf) == NULL)) {
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        int64_t v_n = ((int64_t)(fread(((void *)(v_buf)), ((size_t)(((int64_t)1))), ((size_t)(v_cap)), v_fp)));
        lin_T_RtString _lin_b2 = {0};
        if ((v_n > ((int64_t)0))) {
            _lin_b2 = lin_str_from_bytes(v_buf, v_n);
        } else {
            _lin_b2 = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
        }
        lin_T_RtString v_out = _lin_b2;
        free(((void *)(v_buf)));
        _lin_b1 = v_out;
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_fs_close(void * v_fp) {
    {
        if ((!(((v_fp) == NULL)))) {
            fclose(v_fp);
        }
    }
}

bool lin_os_is_dir(lin_T_RtString v_path) {
    bool _lin_b1 = {0};
    {
        uint8_t * v_cpath = lin_str_to_cstr(v_path);
        uint32_t v_attrs = GetFileAttributesA(((char *)(v_cpath)));
        free(((void *)(v_cpath)));
        _lin_b1 = ((v_attrs != ((uint32_t)(((int64_t)0xFFFFFFFF)))) && ((v_attrs & ((uint32_t)(((int64_t)0x10)))) != ((uint32_t)(((int64_t)0)))));
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtList * lin_os_list_dir(lin_T_RtString v_dir) {
    lin_T_RtList * _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtList * v_out = lin_list_new_traced(((size_t)(((int64_t)sizeof(lin_T_RtString)))), ((int64_t)8), lin_c_ELEM_STR, ((lin_T_RtTypeDesc *)NULL));
        int64_t _lin_b2 = {0};
        if (((v_dir).f_len > ((int64_t)0))) {
            _lin_b2 = (v_dir).f_len;
        } else {
            _lin_b2 = ((int64_t)0);
        }
        int64_t v_n = _lin_b2;
        uint8_t * v_pat = ((uint8_t *)(calloc(((size_t)(((int64_t)1))), ((size_t)((v_n + ((int64_t)4)))))));
        if (((v_pat) == NULL)) {
            lin_g_gGcInhibit -= ((int)(((int64_t)1)));
            lin_T_RtList * _lin_ret = v_out;
            return _lin_ret;
        }
        if (((v_n > ((int64_t)0)) && (!((((v_dir).f_data) == NULL))))) {
            memcpy(((void *)(v_pat)), ((void *)((v_dir).f_data)), ((size_t)(v_n)));
        }
        int64_t v_pos = v_n;
        if ((((v_pos > ((int64_t)0)) && (((v_pat)[(v_pos - ((int64_t)1))]) != ((uint8_t)47u))) && (((v_pat)[(v_pos - ((int64_t)1))]) != ((uint8_t)92u)))) {
            ((v_pat)[v_pos]) = ((uint8_t)92u);
            v_pos += ((int64_t)1);
        }
        ((v_pat)[v_pos]) = ((uint8_t)42u);
        ((v_pat)[(v_pos + ((int64_t)1))]) = ((uint8_t)(((int64_t)0)));
        lin_Arr_U8_320 v_findData = ((lin_Arr_U8_320){0});
        uint8_t * v_fdPtr = ((uint8_t *)((v_findData).data));
        void * v_h = FindFirstFileA(((char *)(v_pat)), v_fdPtr);
        free(((void *)(v_pat)));
        if (((((int64_t)(((int64_t)(uintptr_t)(v_h)))) != (-((int64_t)1))) && (!(((v_h) == NULL))))) {
            while (true) {
                char * v_cFileName = ((char *)(((v_fdPtr) + (((int64_t)44)))));
                if ((!(lin_fn_IsDotOrDotDot(v_cFileName)))) {
                    lin_T_RtString v_entry = lin_str_from_cstr(((uint8_t *)(v_cFileName)));
                    lin_fn_ListPushRtString(v_out, v_entry);
                }
                if ((FindNextFileA(v_h, v_fdPtr) == ((int)(((int64_t)0))))) {
                    break;
                }
            }
            FindClose(v_h);
        }
        if (((v_out)->f_len > ((int64_t)1))) {
            lin_fn_PlatSortRtStrings(((lin_T_RtString *)((v_out)->f_data)), (v_out)->f_len);
        }
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = v_out;
    }
    lin_T_RtList * _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_os_mkdir_all(lin_T_RtString v_dir) {
    if (((v_dir).f_len <= ((int64_t)0))) {
        bool _lin_ret = false;
        return _lin_ret;
    }
    {
        uint8_t * v_buf = lin_str_to_cstr(v_dir);
        int64_t v_n = (v_dir).f_len;
        int64_t v_i = ((int64_t)1);
        while ((v_i < v_n)) {
            uint8_t v_ch = ((v_buf)[v_i]);
            if (((v_ch == ((uint8_t)47u)) || (v_ch == ((uint8_t)92u)))) {
                if ((!(((v_i == ((int64_t)2)) && (((v_buf)[((int64_t)1)]) == ((uint8_t)58u)))))) {
                    ((v_buf)[v_i]) = ((uint8_t)(((int64_t)0)));
                    lin_fn_PlatMkdirSingle(((char *)(v_buf)));
                    ((v_buf)[v_i]) = v_ch;
                }
            }
            v_i += ((int64_t)1);
        }
        lin_fn_PlatMkdirSingle(((char *)(v_buf)));
        free(((void *)(v_buf)));
    }
    bool _lin_ret = lin_os_is_dir(v_dir);
    return _lin_ret;
}

bool lin_os_remove(lin_T_RtString v_path) {
    bool _lin_b1 = {0};
    {
        uint8_t * v_cpath = lin_str_to_cstr(v_path);
        bool v_ok = (remove(((char *)(v_cpath))) == ((int)(((int64_t)0))));
        if ((!(v_ok))) {
            v_ok = (RemoveDirectoryA(((char *)(v_cpath))) != ((int)(((int64_t)0))));
        }
        free(((void *)(v_cpath)));
        _lin_b1 = v_ok;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

int64_t lin_os_now_nanos(void) {
    int64_t _lin_b1 = {0};
    {
        if ((lin_g_gQpfFreq <= ((int64_t)0))) {
            int64_t v_freq = ((int64_t)0);
            QueryPerformanceFrequency((&(v_freq)));
            if ((v_freq <= ((int64_t)0))) {
                v_freq = ((int64_t)1);
            }
            lin_g_gQpfFreq = v_freq;
        }
        int64_t v_cnt = ((int64_t)0);
        QueryPerformanceCounter((&(v_cnt)));
        int64_t v_f = lin_g_gQpfFreq;
        _lin_b1 = ((((v_cnt) / (v_f)) * ((int64_t)1000000000)) + (((((v_cnt) % (v_f)) * ((int64_t)1000000000))) / (v_f)));
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

int64_t lin_os_run_cmd(lin_T_RtString v_cmd) {
    int64_t _lin_b1 = {0};
    {
        uint8_t * v_ccmd = lin_str_to_cstr(v_cmd);
        int64_t v_rc = ((int64_t)(system(((char *)(v_ccmd)))));
        free(((void *)(v_ccmd)));
        _lin_b1 = v_rc;
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_os_host_os(void) {
    lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)"windows"), ((int64_t)7));
    return _lin_ret;
}

lin_T_RtString lin_os_host_arch(void) {
    lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)"x86_64"), ((int64_t)6));
    return _lin_ret;
}

void lin_bench_run(char * v_name, lin_CF_CFunc_Fn__Unit v_fn) {
    {
        (v_fn)();
        int64_t v_iters = ((int64_t)1);
        int64_t v_elapsed = ((int64_t)0);
        while (true) {
            int64_t v_t0 = lin_os_now_nanos();
            int64_t v_i = ((int64_t)0);
            while ((v_i < v_iters)) {
                (v_fn)();
                v_i += ((int64_t)1);
            }
            v_elapsed = (lin_os_now_nanos() - v_t0);
            if (((v_elapsed >= ((int64_t)200000000)) || (v_iters >= ((int64_t)100000000)))) {
                break;
            }
            v_iters *= ((int64_t)2);
        }
        if ((v_elapsed <= ((int64_t)0))) {
            v_elapsed = ((int64_t)1);
        }
        int64_t v_nsPerOp = ((v_elapsed) / (v_iters));
        printf(((char *)"BENCH %-32s %10lld ops %10lld ns/op\n"), v_name, ((long long)(v_iters)), ((long long)(v_nsPerOp)));
        fflush(((void *)NULL));
    }
}

void lin_bench_iter(lin_T_RtString v_name, int64_t v_bytesPerOp, lin_CF_CFunc_Fn_RawPtr__CVoid__Unit v_fn, void * v_env) {
    {
        (v_fn)(v_env);
        int64_t v_iters = ((int64_t)1);
        int64_t v_elapsed = ((int64_t)0);
        while (true) {
            int64_t v_t0 = lin_os_now_nanos();
            int64_t v_i = ((int64_t)0);
            while ((v_i < v_iters)) {
                (v_fn)(v_env);
                v_i += ((int64_t)1);
            }
            v_elapsed = (lin_os_now_nanos() - v_t0);
            if (((v_elapsed >= ((int64_t)200000000)) || (v_iters >= ((int64_t)100000000)))) {
                break;
            }
            v_iters *= ((int64_t)2);
        }
        if ((v_elapsed <= ((int64_t)0))) {
            v_elapsed = ((int64_t)1);
        }
        int64_t v_nsPerOp = ((v_elapsed) / (v_iters));
        int _lin_b1 = {0};
        if (((v_name).f_len > ((int64_t)0))) {
            _lin_b1 = ((int)((v_name).f_len));
        } else {
            _lin_b1 = ((int)(((int64_t)0)));
        }
        int v_nLen = _lin_b1;
        char * _lin_b2 = {0};
        if ((!((((v_name).f_data) == NULL)))) {
            _lin_b2 = (v_name).f_data;
        } else {
            _lin_b2 = ((char *)"");
        }
        char * v_nPtr = _lin_b2;
        if ((v_bytesPerOp > ((int64_t)0))) {
            double v_mbPerSec = (((((double)(v_bytesPerOp)) * ((double)(v_iters))) * ((double)1000000000.0)) / (((double)1048576.0) * ((double)(v_elapsed))));
            printf(((char *)"BENCH %-32.*s %10lld ops %10lld ns/op %8.1f MB/s\n"), v_nLen, v_nPtr, ((long long)(v_iters)), ((long long)(v_nsPerOp)), v_mbPerSec);
        } else {
            printf(((char *)"BENCH %-32.*s %10lld ops %10lld ns/op\n"), v_nLen, v_nPtr, ((long long)(v_iters)), ((long long)(v_nsPerOp)));
        }
        fflush(((void *)NULL));
    }
}

void * lin_plat_mutex_create(void) {
    void * _lin_b1 = {0};
    {
        void * v_m = calloc(((size_t)(((int64_t)1))), ((size_t)(((int64_t)8))));
        if ((!(((v_m) == NULL)))) {
            InitializeSRWLock(v_m);
        }
        _lin_b1 = v_m;
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_plat_mutex_lock(void * v_m) {
    {
        if ((!(((v_m) == NULL)))) {
            AcquireSRWLockExclusive(v_m);
        }
    }
}

void lin_plat_mutex_unlock(void * v_m) {
    {
        if ((!(((v_m) == NULL)))) {
            ReleaseSRWLockExclusive(v_m);
        }
    }
}

void * lin_plat_chan_create(void) {
    void * _lin_b1 = {0};
    {
        lin_T_RtPlatChanSync * v_s = ((lin_T_RtPlatChanSync *)(calloc(((size_t)(((int64_t)1))), ((size_t)(((int64_t)sizeof(lin_T_RtPlatChanSync)))))));
        if ((!(((v_s) == NULL)))) {
            InitializeSRWLock(((void *)((&((v_s)->f_lock)))));
            InitializeConditionVariable(((void *)((&((v_s)->f_notEmpty)))));
            InitializeConditionVariable(((void *)((&((v_s)->f_notFull)))));
        }
        _lin_b1 = ((void *)(v_s));
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_plat_chan_lock(void * v_s) {
    {
        lin_T_RtPlatChanSync * v_p = ((lin_T_RtPlatChanSync *)(v_s));
        AcquireSRWLockExclusive(((void *)((&((v_p)->f_lock)))));
    }
}

void lin_plat_chan_unlock(void * v_s) {
    {
        lin_T_RtPlatChanSync * v_p = ((lin_T_RtPlatChanSync *)(v_s));
        ReleaseSRWLockExclusive(((void *)((&((v_p)->f_lock)))));
    }
}

void lin_plat_chan_wait_not_empty(void * v_s) {
    {
        lin_T_RtPlatChanSync * v_p = ((lin_T_RtPlatChanSync *)(v_s));
        SleepConditionVariableSRW(((void *)((&((v_p)->f_notEmpty)))), ((void *)((&((v_p)->f_lock)))), ((uint32_t)(((int64_t)0xFFFFFFFF))), ((uint32_t)(((int64_t)0))));
    }
}

void lin_plat_chan_wait_not_full(void * v_s) {
    {
        lin_T_RtPlatChanSync * v_p = ((lin_T_RtPlatChanSync *)(v_s));
        SleepConditionVariableSRW(((void *)((&((v_p)->f_notFull)))), ((void *)((&((v_p)->f_lock)))), ((uint32_t)(((int64_t)0xFFFFFFFF))), ((uint32_t)(((int64_t)0))));
    }
}

void lin_plat_chan_signal_not_empty(void * v_s) {
    {
        lin_T_RtPlatChanSync * v_p = ((lin_T_RtPlatChanSync *)(v_s));
        WakeConditionVariable(((void *)((&((v_p)->f_notEmpty)))));
    }
}

void lin_plat_chan_signal_not_full(void * v_s) {
    {
        lin_T_RtPlatChanSync * v_p = ((lin_T_RtPlatChanSync *)(v_s));
        WakeConditionVariable(((void *)((&((v_p)->f_notFull)))));
    }
}

void lin_plat_chan_broadcast_all(void * v_s) {
    {
        lin_T_RtPlatChanSync * v_p = ((lin_T_RtPlatChanSync *)(v_s));
        WakeAllConditionVariable(((void *)((&((v_p)->f_notEmpty)))));
        WakeAllConditionVariable(((void *)((&((v_p)->f_notFull)))));
    }
}

void * lin_plat_cond_create(void) {
    void * _lin_b1 = {0};
    {
        void * v_c = calloc(((size_t)(((int64_t)1))), ((size_t)(((int64_t)8))));
        if ((!(((v_c) == NULL)))) {
            InitializeConditionVariable(v_c);
        }
        _lin_b1 = v_c;
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_plat_cond_wait(void * v_c, void * v_lock) {
    {
        if (((!(((v_c) == NULL))) && (!(((v_lock) == NULL))))) {
            SleepConditionVariableSRW(v_c, v_lock, ((uint32_t)(((int64_t)0xFFFFFFFF))), ((uint32_t)(((int64_t)0))));
        }
    }
}

void lin_plat_cond_signal(void * v_c) {
    {
        if ((!(((v_c) == NULL)))) {
            WakeConditionVariable(v_c);
        }
    }
}

void * lin_plat_thread_spawn(void * v_taskPtr) {
    void * _lin_b1 = {0};
    {
        _lin_b1 = CreateThread(((void *)NULL), ((size_t)(((int64_t)0))), ((lin_CF_CFunc_Fn_RawPtr__CVoid__U32)lin_fn_WinThreadEntry), v_taskPtr, ((uint32_t)(((int64_t)0))), ((uint32_t *)NULL));
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_plat_thread_join(void * v_handle) {
    {
        if ((!(((v_handle) == NULL)))) {
            WaitForSingleObject(v_handle, ((uint32_t)(((int64_t)0xFFFFFFFF))));
            CloseHandle(v_handle);
        }
    }
}

lin_T_RtString lin_str_concat(lin_T_RtString v_a, lin_T_RtString v_b) {
    lin_T_RtString _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        int64_t v_total = ((v_a).f_len + (v_b).f_len);
        char * v_buf = lin_fn_GcAllocRawBytes((v_total + ((int64_t)1)));
        if (((v_a).f_len > ((int64_t)0))) {
            memcpy(((void *)(v_buf)), ((void *)((v_a).f_data)), ((size_t)((v_a).f_len)));
        }
        if (((v_b).f_len > ((int64_t)0))) {
            memcpy(((void *)(((v_buf) + ((v_a).f_len)))), ((void *)((v_b).f_data)), ((size_t)((v_b).f_len)));
        }
        ((v_buf)[v_total]) = ((char)(((int64_t)0)));
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = lin_fn_RtStrHeap(v_buf, v_total);
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

uint8_t lin_str_byte_at(lin_T_RtString v_s, int64_t v_idx) {
    uint8_t _lin_b1 = {0};
    {
        if (((v_idx < ((int64_t)0)) || (v_idx >= (v_s).f_len))) {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            int v_n = snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"string index %lld out of bounds (len %lld)"), ((long long)(v_idx)), ((long long)((v_s).f_len)));
            lin_panic(lin_fn_RtStrLit(v_p, ((int64_t)(v_n))));
        }
        _lin_b1 = ((((uint8_t *)((v_s).f_data)))[v_idx]);
    }
    uint8_t _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_str_slice(lin_T_RtString v_s, int64_t v_startIn, int64_t v_endIn) {
    int64_t v_start = v_startIn;
    int64_t v_end = v_endIn;
    if ((v_start < ((int64_t)0))) {
        v_start = ((int64_t)0);
    }
    if ((v_end > (v_s).f_len)) {
        v_end = (v_s).f_len;
    }
    if ((v_start > v_end)) {
        v_start = v_end;
    }
    int64_t v_n = (v_end - v_start);
    if ((v_n == ((int64_t)0))) {
        lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
        return _lin_ret;
    }
    lin_T_RtString _lin_b1 = {0};
    {
        if (((v_s).f_heap == ((uint8_t)(((int64_t)0))))) {
            lin_T_RtString _lin_ret = lin_fn_RtStrLit((((v_s).f_data) + (v_start)), v_n);
            return _lin_ret;
        }
        char * v_buf = lin_fn_GcAllocRawBytes((v_n + ((int64_t)1)));
        memcpy(((void *)(v_buf)), ((void *)((((v_s).f_data) + (v_start)))), ((size_t)(v_n)));
        ((v_buf)[v_n]) = ((char)(((int64_t)0)));
        _lin_b1 = lin_fn_RtStrHeap(v_buf, v_n);
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_str_contains(lin_T_RtString v_s, lin_T_RtString v_sub) {
    if (((v_sub).f_len == ((int64_t)0))) {
        bool _lin_ret = true;
        return _lin_ret;
    }
    if (((v_sub).f_len > (v_s).f_len)) {
        bool _lin_ret = false;
        return _lin_ret;
    }
    bool _lin_b1 = {0};
    {
        int64_t v_i = ((int64_t)0);
        while ((v_i <= ((v_s).f_len - (v_sub).f_len))) {
            if ((memcmp(((void *)((((v_s).f_data) + (v_i)))), ((void *)((v_sub).f_data)), ((size_t)((v_sub).f_len))) == ((int)(((int64_t)0))))) {
                bool _lin_ret = true;
                return _lin_ret;
            }
            v_i += ((int64_t)1);
        }
        _lin_b1 = false;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_i64_to_str(int64_t v_n) {
    lin_T_RtString _lin_b1 = {0};
    {
        lin_Arr_CChar_32 v_tmp = ((lin_Arr_CChar_32){0});
        char * v_p = ((char *)((v_tmp).data));
        int64_t v_len = ((int64_t)(snprintf(v_p, ((size_t)(((int64_t)32))), ((char *)"%lld"), ((long long)(v_n)))));
        char * v_buf = lin_fn_GcAllocRawBytes((v_len + ((int64_t)1)));
        memcpy(((void *)(v_buf)), ((void *)(v_p)), ((size_t)((v_len + ((int64_t)1)))));
        _lin_b1 = lin_fn_RtStrHeap(v_buf, v_len);
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

void * lin_raw_alloc(int64_t v_bytes) {
    int64_t _lin_b1 = {0};
    if ((v_bytes <= ((int64_t)0))) {
        _lin_b1 = ((int64_t)1);
    } else {
        _lin_b1 = v_bytes;
    }
    int64_t v_sz = _lin_b1;
    void * _lin_ret = calloc(((size_t)(((int64_t)1))), ((size_t)(v_sz)));
    return _lin_ret;
}

void lin_raw_free(void * v_ptr) {
    free(v_ptr);
}

uint8_t * lin_str_as_raw_ptr(lin_T_RtString v_s) {
    uint8_t * _lin_ret = ((uint8_t *)((v_s).f_data));
    return _lin_ret;
}

uint8_t * lin_str_to_cstr(lin_T_RtString v_s) {
    int64_t _lin_b1 = {0};
    if (((v_s).f_len > ((int64_t)0))) {
        _lin_b1 = (v_s).f_len;
    } else {
        _lin_b1 = ((int64_t)0);
    }
    int64_t v_n = _lin_b1;
    uint8_t * _lin_b2 = {0};
    {
        uint8_t * v_buf = ((uint8_t *)(calloc(((size_t)(((int64_t)1))), ((size_t)((v_n + ((int64_t)1)))))));
        if (((v_buf) == NULL)) {
            char * v_msg = ((char *)"lin runtime: out of memory in ToCString\n");
            lin_plat_write_stderr(v_msg, ((int64_t)(strlen(v_msg))), false);
            abort();
        }
        if (((v_n > ((int64_t)0)) && (!((((v_s).f_data) == NULL))))) {
            memcpy(((void *)(v_buf)), ((void *)((v_s).f_data)), ((size_t)(v_n)));
        }
        ((v_buf)[v_n]) = ((uint8_t)(((int64_t)0)));
        _lin_b2 = v_buf;
    }
    uint8_t * _lin_ret = _lin_b2;
    return _lin_ret;
}

lin_T_RtString lin_str_from_cstr(uint8_t * v_p) {
    if (((v_p) == NULL)) {
        lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
        return _lin_ret;
    }
    lin_T_RtString _lin_b1 = {0};
    {
        int64_t v_len = ((int64_t)(strlen(((char *)(v_p)))));
        _lin_b1 = lin_str_from_bytes(v_p, v_len);
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_str_from_bytes(uint8_t * v_p, int64_t v_len) {
    if ((((v_p) == NULL) || (v_len <= ((int64_t)0)))) {
        lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
        return _lin_ret;
    }
    lin_T_RtString _lin_b1 = {0};
    {
        char * v_buf = lin_fn_GcAllocRawBytes((v_len + ((int64_t)1)));
        memcpy(((void *)(v_buf)), ((void *)(v_p)), ((size_t)(v_len)));
        ((v_buf)[v_len]) = ((char)(((int64_t)0)));
        _lin_b1 = lin_fn_RtStrHeap(v_buf, v_len);
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtStringBuilder * lin_sb_new(void) {
    lin_T_RtStringBuilder * _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtStringBuilder * v_sb = ((lin_T_RtStringBuilder *)(lin_fn_GcAllocRaw((&(lin_g_gSbDesc)), ((size_t)(((int64_t)sizeof(lin_T_RtStringBuilder)))))));
        int64_t v_cap = ((int64_t)32);
        char * v_data = lin_fn_GcAllocRawBytes(v_cap);
        (*(v_sb)) = ((lin_T_RtStringBuilder){ .f_data = v_data, .f_len = ((int64_t)0), .f_cap = v_cap });
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = v_sb;
    }
    lin_T_RtStringBuilder * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_sb_append(lin_T_RtStringBuilder * v_sbPtr, lin_T_RtString v_s) {
    if (((v_s).f_len <= ((int64_t)0))) {
        return;
    }
    {
        lin_fn_SbGrow(v_sbPtr, (v_s).f_len);
        lin_T_RtStringBuilder v_sb = (*(v_sbPtr));
        memcpy(((void *)((((v_sb).f_data) + ((v_sb).f_len)))), ((void *)((v_s).f_data)), ((size_t)((v_s).f_len)));
        (v_sb).f_len += (v_s).f_len;
        (*(v_sbPtr)) = v_sb;
    }
}

void lin_sb_append_i64(lin_T_RtStringBuilder * v_sbPtr, int64_t v_n) {
    {
        lin_Arr_CChar_32 v_tmp = ((lin_Arr_CChar_32){0});
        char * v_p = ((char *)((v_tmp).data));
        int64_t v_len = ((int64_t)(snprintf(v_p, ((size_t)(((int64_t)32))), ((char *)"%lld"), ((long long)(v_n)))));
        lin_fn_SbAppendCstrLen(v_sbPtr, v_p, v_len);
    }
}

void lin_sb_append_u64(lin_T_RtStringBuilder * v_sbPtr, uint64_t v_n) {
    {
        lin_Arr_CChar_32 v_tmp = ((lin_Arr_CChar_32){0});
        char * v_p = ((char *)((v_tmp).data));
        int64_t v_len = ((int64_t)(snprintf(v_p, ((size_t)(((int64_t)32))), ((char *)"%llu"), ((unsigned long long)(v_n)))));
        lin_fn_SbAppendCstrLen(v_sbPtr, v_p, v_len);
    }
}

void lin_sb_append_f64(lin_T_RtStringBuilder * v_sbPtr, double v_v) {
    {
        lin_Arr_CChar_64 v_tmp = ((lin_Arr_CChar_64){0});
        char * v_p = ((char *)((v_tmp).data));
        int64_t v_len = ((int64_t)(snprintf(v_p, ((size_t)(((int64_t)64))), ((char *)"%.15g"), v_v)));
        lin_fn_SbAppendCstrLen(v_sbPtr, v_p, v_len);
    }
}

void lin_sb_append_bool(lin_T_RtStringBuilder * v_sbPtr, bool v_b) {
    if (v_b) {
        lin_fn_SbAppendCstrLen(v_sbPtr, ((char *)"true"), ((int64_t)4));
    } else {
        lin_fn_SbAppendCstrLen(v_sbPtr, ((char *)"false"), ((int64_t)5));
    }
}

void lin_sb_append_char(lin_T_RtStringBuilder * v_sbPtr, uint32_t v_c) {
    {
        lin_fn_SbGrow(v_sbPtr, ((int64_t)1));
        lin_T_RtStringBuilder v_sb = (*(v_sbPtr));
        (((v_sb).f_data)[(v_sb).f_len]) = ((char)(((uint8_t)(v_c))));
        (v_sb).f_len += ((int64_t)1);
        (*(v_sbPtr)) = v_sb;
    }
}

void lin_sb_append_rune(lin_T_RtStringBuilder * v_sbPtr, uint32_t v_cp) {
    {
        lin_Arr_CChar_4 v_buf = ((lin_Arr_CChar_4){0});
        char * v_p = ((char *)((v_buf).data));
        uint64_t v_v = ((uint64_t)(v_cp));
        int64_t v_len = ((int64_t)0);
        if ((v_v <= ((uint64_t)0x7FULL))) {
            (*(v_p)) = ((char)(((uint8_t)(v_v))));
            v_len = ((int64_t)1);
        } else {
            if ((v_v <= ((uint64_t)0x7FFULL))) {
                ((v_p)[((int64_t)0)]) = ((char)(((uint8_t)((((uint64_t)0xC0ULL) | (v_v >> ((int64_t)6)))))));
                ((v_p)[((int64_t)1)]) = ((char)(((uint8_t)((((uint64_t)0x80ULL) | (v_v & ((uint64_t)0x3FULL)))))));
                v_len = ((int64_t)2);
            } else {
                if ((v_v <= ((uint64_t)0xFFFFULL))) {
                    ((v_p)[((int64_t)0)]) = ((char)(((uint8_t)((((uint64_t)0xE0ULL) | (v_v >> ((int64_t)12)))))));
                    ((v_p)[((int64_t)1)]) = ((char)(((uint8_t)((((uint64_t)0x80ULL) | ((v_v >> ((int64_t)6)) & ((uint64_t)0x3FULL)))))));
                    ((v_p)[((int64_t)2)]) = ((char)(((uint8_t)((((uint64_t)0x80ULL) | (v_v & ((uint64_t)0x3FULL)))))));
                    v_len = ((int64_t)3);
                } else {
                    if ((v_v <= ((uint64_t)0x10FFFFULL))) {
                        ((v_p)[((int64_t)0)]) = ((char)(((uint8_t)((((uint64_t)0xF0ULL) | (v_v >> ((int64_t)18)))))));
                        ((v_p)[((int64_t)1)]) = ((char)(((uint8_t)((((uint64_t)0x80ULL) | ((v_v >> ((int64_t)12)) & ((uint64_t)0x3FULL)))))));
                        ((v_p)[((int64_t)2)]) = ((char)(((uint8_t)((((uint64_t)0x80ULL) | ((v_v >> ((int64_t)6)) & ((uint64_t)0x3FULL)))))));
                        ((v_p)[((int64_t)3)]) = ((char)(((uint8_t)((((uint64_t)0x80ULL) | (v_v & ((uint64_t)0x3FULL)))))));
                        v_len = ((int64_t)4);
                    } else {
                        (*(v_p)) = ((char)(((int64_t)63)));
                        v_len = ((int64_t)1);
                    }
                }
            }
        }
        lin_fn_SbAppendCstrLen(v_sbPtr, v_p, v_len);
    }
}

int64_t lin_sb_len(lin_T_RtStringBuilder * v_sbPtr) {
    int64_t _lin_ret = (v_sbPtr)->f_len;
    return _lin_ret;
}

lin_T_RtString lin_sb_build(lin_T_RtStringBuilder * v_sbPtr) {
    lin_T_RtString _lin_b1 = {0};
    {
        lin_T_RtStringBuilder v_sb = (*(v_sbPtr));
        char * v_buf = lin_fn_GcAllocRawBytes(((v_sb).f_len + ((int64_t)1)));
        if (((v_sb).f_len > ((int64_t)0))) {
            memcpy(((void *)(v_buf)), ((void *)((v_sb).f_data)), ((size_t)((v_sb).f_len)));
        }
        ((v_buf)[(v_sb).f_len]) = ((char)(((int64_t)0)));
        _lin_b1 = lin_fn_RtStrHeap(v_buf, (v_sb).f_len);
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_print_i64(int64_t v_v, bool v_nl) {
    {
        if (v_nl) {
            printf(((char *)"%lld\n"), ((long long)(v_v)));
        } else {
            printf(((char *)"%lld"), ((long long)(v_v)));
        }
    }
}

void lin_print_u64(uint64_t v_v, bool v_nl) {
    {
        if (v_nl) {
            printf(((char *)"%llu\n"), ((unsigned long long)(v_v)));
        } else {
            printf(((char *)"%llu"), ((unsigned long long)(v_v)));
        }
    }
}

void lin_print_f64(double v_v, bool v_nl) {
    {
        if (v_nl) {
            printf(((char *)"%g\n"), v_v);
        } else {
            printf(((char *)"%g"), v_v);
        }
    }
}

void lin_print_bool(bool v_v, bool v_nl) {
    {
        if (v_v) {
            lin_plat_write_stdout(((char *)"true"), ((int64_t)4), v_nl);
        } else {
            lin_plat_write_stdout(((char *)"false"), ((int64_t)5), v_nl);
        }
    }
}

void lin_print_char(uint32_t v_v, bool v_nl) {
    {
        if ((((int64_t)(v_v)) < ((int64_t)0x80))) {
            if (v_nl) {
                printf(((char *)"%c\n"), ((int)(v_v)));
            } else {
                printf(((char *)"%c"), ((int)(v_v)));
            }
        } else {
            if (v_nl) {
                printf(((char *)"\\u{%X}\n"), ((unsigned int)(v_v)));
            } else {
                printf(((char *)"\\u{%X}"), ((unsigned int)(v_v)));
            }
        }
    }
}

void lin_print_str(lin_T_RtString v_s, bool v_nl) {
    lin_plat_write_stdout((v_s).f_data, (v_s).f_len, v_nl);
}

lin_T_RtMutex * lin_mutex_new_traced(size_t v_valSizeIn, void * v_initVal, int v_valKind, lin_T_RtTypeDesc * v_valDesc) {
    lin_T_RtMutex * _lin_b1 = {0};
    {
        size_t _lin_b2 = {0};
        if ((((int64_t)(v_valSizeIn)) > ((int64_t)0))) {
            _lin_b2 = v_valSizeIn;
        } else {
            _lin_b2 = ((size_t)(((int64_t)1)));
        }
        size_t v_vsz = _lin_b2;
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtMutex * v_mPtr = ((lin_T_RtMutex *)(lin_fn_GcAllocRaw((&(lin_g_gMutexDesc)), ((size_t)(((int64_t)sizeof(lin_T_RtMutex)))))));
        void * v_valBuf = lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), v_vsz);
        if ((!(((v_initVal) == NULL)))) {
            memcpy(v_valBuf, v_initVal, v_vsz);
        }
        void * v_osLock = lin_plat_mutex_create();
        (*(v_mPtr)) = ((lin_T_RtMutex){ .f_val = v_valBuf, .f_valSize = v_vsz, .f_valKind = v_valKind, .f_valDesc = v_valDesc, .f_osLock = v_osLock });
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = v_mPtr;
    }
    lin_T_RtMutex * _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtMutex * lin_mutex_new(void) {
    lin_T_RtMutex * _lin_ret = lin_mutex_new_traced(((size_t)(((int64_t)1))), ((void *)NULL), lin_c_ELEM_RAW, ((lin_T_RtTypeDesc *)NULL));
    return _lin_ret;
}

void * lin_mutex_val_ptr(lin_T_RtMutex * v_mPtr) {
    void * _lin_ret = (v_mPtr)->f_val;
    return _lin_ret;
}

void lin_mutex_lock(lin_T_RtMutex * v_mPtr) {
    lin_plat_mutex_lock((v_mPtr)->f_osLock);
}

void lin_mutex_unlock(lin_T_RtMutex * v_mPtr) {
    lin_plat_mutex_unlock((v_mPtr)->f_osLock);
}

lin_T_RtChannel * lin_chan_new_traced(size_t v_elemSizeIn, int64_t v_capIn, int v_elemKind, lin_T_RtTypeDesc * v_elemDesc) {
    int64_t _lin_b1 = {0};
    if ((v_capIn <= ((int64_t)0))) {
        _lin_b1 = ((int64_t)1);
    } else {
        _lin_b1 = v_capIn;
    }
    int64_t v_cap = _lin_b1;
    size_t _lin_b2 = {0};
    if ((((int64_t)(v_elemSizeIn)) <= ((int64_t)0))) {
        _lin_b2 = ((size_t)(((int64_t)1)));
    } else {
        _lin_b2 = v_elemSizeIn;
    }
    size_t v_esz = _lin_b2;
    lin_T_RtChannel * _lin_b3 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtChannel * v_chPtr = ((lin_T_RtChannel *)(lin_fn_GcAllocRaw((&(lin_g_gChanDesc)), ((size_t)(((int64_t)sizeof(lin_T_RtChannel)))))));
        uint8_t * v_buf = ((uint8_t *)(lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)((((int64_t)(v_esz)) * v_cap))))));
        void * v_osSync = lin_plat_chan_create();
        (*(v_chPtr)) = ((lin_T_RtChannel){ .f_buf = v_buf, .f_cap = v_cap, .f_head = ((int64_t)0), .f_count = ((int64_t)0), .f_elemSize = v_esz, .f_elemKind = v_elemKind, .f_elemDesc = v_elemDesc, .f_closed = false, .f_osSync = v_osSync, .f_waiters = ((lin_T_RtChanWaitNode *)NULL) });
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b3 = v_chPtr;
    }
    lin_T_RtChannel * _lin_ret = _lin_b3;
    return _lin_ret;
}

bool lin_chan_send_res(lin_T_RtChannel * v_chPtr, void * v_val) {
    bool _lin_b1 = {0};
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        while (((!((v_chPtr)->f_closed)) && ((v_chPtr)->f_count >= (v_chPtr)->f_cap))) {
            lin_plat_chan_wait_not_full(v_osSync);
        }
        lin_T_RtChannel v_ch = (*(v_chPtr));
        if ((v_ch).f_closed) {
            lin_plat_chan_unlock(v_osSync);
            bool _lin_ret = false;
            return _lin_ret;
        }
        int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
        int64_t v_tail = ((((v_ch).f_head + (v_ch).f_count)) % ((v_ch).f_cap));
        memcpy(((void *)((((v_ch).f_buf) + ((v_esz * v_tail))))), v_val, (v_ch).f_elemSize);
        (v_ch).f_count += ((int64_t)1);
        (*(v_chPtr)) = v_ch;
        lin_plat_chan_signal_not_empty(v_osSync);
        lin_fn_NotifyChanWaiters(v_chPtr);
        lin_plat_chan_unlock(v_osSync);
        _lin_b1 = true;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

int lin_chan_try_send(lin_T_RtChannel * v_chPtr, void * v_val) {
    int _lin_b1 = {0};
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        lin_T_RtChannel v_ch = (*(v_chPtr));
        if ((v_ch).f_closed) {
            lin_plat_chan_unlock(v_osSync);
            int _lin_ret = ((int)(((int64_t)2)));
            return _lin_ret;
        }
        if (((v_ch).f_count >= (v_ch).f_cap)) {
            lin_plat_chan_unlock(v_osSync);
            int _lin_ret = ((int)(((int64_t)1)));
            return _lin_ret;
        }
        int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
        int64_t v_tail = ((((v_ch).f_head + (v_ch).f_count)) % ((v_ch).f_cap));
        memcpy(((void *)((((v_ch).f_buf) + ((v_esz * v_tail))))), v_val, (v_ch).f_elemSize);
        (v_ch).f_count += ((int64_t)1);
        (*(v_chPtr)) = v_ch;
        lin_plat_chan_signal_not_empty(v_osSync);
        lin_fn_NotifyChanWaiters(v_chPtr);
        lin_plat_chan_unlock(v_osSync);
        _lin_b1 = ((int)(((int64_t)0)));
    }
    int _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_chan_recv(lin_T_RtChannel * v_chPtr, void * v_outVal) {
    bool _lin_b1 = {0};
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        while ((((v_chPtr)->f_count == ((int64_t)0)) && (!((v_chPtr)->f_closed)))) {
            lin_plat_chan_wait_not_empty(v_osSync);
        }
        lin_T_RtChannel v_ch = (*(v_chPtr));
        if (((v_ch).f_count == ((int64_t)0))) {
            memset(v_outVal, ((int)(((int64_t)0))), (v_ch).f_elemSize);
            lin_plat_chan_unlock(v_osSync);
            bool _lin_ret = false;
            return _lin_ret;
        }
        int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
        memcpy(v_outVal, ((void *)((((v_ch).f_buf) + ((v_esz * (v_ch).f_head))))), (v_ch).f_elemSize);
        (v_ch).f_head = ((((v_ch).f_head + ((int64_t)1))) % ((v_ch).f_cap));
        (v_ch).f_count -= ((int64_t)1);
        (*(v_chPtr)) = v_ch;
        lin_plat_chan_signal_not_full(v_osSync);
        lin_fn_NotifyChanWaiters(v_chPtr);
        lin_plat_chan_unlock(v_osSync);
        _lin_b1 = true;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

int lin_chan_try_recv(lin_T_RtChannel * v_chPtr, void * v_outVal) {
    int _lin_b1 = {0};
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        lin_T_RtChannel v_ch = (*(v_chPtr));
        if (((v_ch).f_count == ((int64_t)0))) {
            memset(v_outVal, ((int)(((int64_t)0))), (v_ch).f_elemSize);
            bool v_isCl = (v_ch).f_closed;
            lin_plat_chan_unlock(v_osSync);
            int _lin_b2 = {0};
            if (v_isCl) {
                _lin_b2 = ((int)(((int64_t)2)));
            } else {
                _lin_b2 = ((int)(((int64_t)1)));
            }
            int _lin_ret = _lin_b2;
            return _lin_ret;
        }
        int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
        memcpy(v_outVal, ((void *)((((v_ch).f_buf) + ((v_esz * (v_ch).f_head))))), (v_ch).f_elemSize);
        (v_ch).f_head = ((((v_ch).f_head + ((int64_t)1))) % ((v_ch).f_cap));
        (v_ch).f_count -= ((int64_t)1);
        (*(v_chPtr)) = v_ch;
        lin_plat_chan_signal_not_full(v_osSync);
        lin_fn_NotifyChanWaiters(v_chPtr);
        lin_plat_chan_unlock(v_osSync);
        _lin_b1 = ((int)(((int64_t)0)));
    }
    int _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_chan_close(lin_T_RtChannel * v_chPtr) {
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        if ((!((v_chPtr)->f_closed))) {
            (v_chPtr)->f_closed = true;
            lin_plat_chan_broadcast_all(v_osSync);
            lin_fn_NotifyChanWaiters(v_chPtr);
        }
        lin_plat_chan_unlock(v_osSync);
    }
}

int64_t lin_chan_len(lin_T_RtChannel * v_chPtr) {
    int64_t _lin_b1 = {0};
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        int64_t v_n = (v_chPtr)->f_count;
        lin_plat_chan_unlock(v_osSync);
        _lin_b1 = v_n;
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

int64_t lin_chan_cap(lin_T_RtChannel * v_chPtr) {
    int64_t _lin_b1 = {0};
    {
        _lin_b1 = (v_chPtr)->f_cap;
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_chan_is_closed(lin_T_RtChannel * v_chPtr) {
    bool _lin_b1 = {0};
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        bool v_c = (v_chPtr)->f_closed;
        lin_plat_chan_unlock(v_osSync);
        _lin_b1 = v_c;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

int64_t lin_chan_select(lin_T_RtSelectCase * v_casesPtr, int64_t v_count, bool v_hasDefault, bool * v_outOk) {
    int64_t _lin_b1 = {0};
    {
        if (((v_count <= ((int64_t)0)) || ((v_casesPtr) == NULL))) {
            if ((!(((v_outOk) == NULL)))) {
                (*(v_outOk)) = false;
            }
            if (v_hasDefault) {
                int64_t _lin_ret = (-((int64_t)1));
                return _lin_ret;
            }
            lin_T_RtSelectSignal * v_sig = lin_fn_EnsureSelectSignal();
            lin_plat_mutex_lock((v_sig)->f_lock);
            (v_sig)->f_notified = false;
            while ((!((v_sig)->f_notified))) {
                lin_plat_cond_wait((v_sig)->f_cond, (v_sig)->f_lock);
            }
            lin_plat_mutex_unlock((v_sig)->f_lock);
            int64_t _lin_ret = (-((int64_t)1));
            return _lin_ret;
        }
        if ((v_count <= ((int64_t)64))) {
            lin_Arr_RawPtr__RtChannel_64 v_uniqBuf = ((lin_Arr_RawPtr__RtChannel_64){0});
            lin_Arr_RtChanWaitNode_64 v_waitBuf = ((lin_Arr_RtChanWaitNode_64){0});
            int64_t _lin_ret = lin_fn_SelectRunWithBufs(v_casesPtr, v_count, v_hasDefault, v_outOk, ((lin_T_RtChannel * *)((v_uniqBuf).data)), ((lin_T_RtChanWaitNode *)((v_waitBuf).data)));
            return _lin_ret;
        }
        lin_T_RtChannel * * v_uniqHeap = ((lin_T_RtChannel * *)(calloc(((size_t)(v_count)), ((size_t)(((int64_t)sizeof(lin_T_RtChannel *)))))));
        lin_T_RtChanWaitNode * v_waitHeap = ((lin_T_RtChanWaitNode *)(calloc(((size_t)(v_count)), ((size_t)(((int64_t)sizeof(lin_T_RtChanWaitNode)))))));
        int64_t v_res = lin_fn_SelectRunWithBufs(v_casesPtr, v_count, v_hasDefault, v_outOk, v_uniqHeap, v_waitHeap);
        free(((void *)(v_uniqHeap)));
        free(((void *)(v_waitHeap)));
        _lin_b1 = v_res;
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_rt_task_run_and_cleanup(void * v_rawTask) {
    {
        lin_T_RtTask * v_tPtr = ((lin_T_RtTask *)(v_rawTask));
        lin_gc_top_frame = ((lin_T_RtGcRootFrame *)NULL);
        lin_fn_DeferResetThread();
        lin_g_gGcInhibit = ((int)(((int64_t)0)));
        lin_T_RtString v_errMsg = lin_fn_RtStrLit(((char *)NULL), ((int64_t)0));
        bool v_ok = lin_recover_run(((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_LinTaskRecoverTramp), v_rawTask, (&(v_errMsg)));
        if ((!(v_ok))) {
            (v_tPtr)->f_panicked = true;
            (v_tPtr)->f_panicMsg = v_errMsg;
        }
        lin_fn_DeferCleanupThread();
        lin_plat_gc_lock();
        lin_g_gActiveThreads -= ((int)(((int64_t)1)));
        lin_plat_gc_unlock();
    }
}

lin_T_RtTask * lin_task_spawn_traced(lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Unit v_fn, void * v_env, size_t v_resSizeIn, int v_resKind, lin_T_RtTypeDesc * v_resDesc) {
    lin_T_RtTask * _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtTask * v_tPtr = ((lin_T_RtTask *)(lin_fn_GcAllocRaw((&(lin_g_gTaskDesc)), ((size_t)(((int64_t)sizeof(lin_T_RtTask)))))));
        void * v_resPtr = ((void *)NULL);
        if ((((int64_t)(v_resSizeIn)) > ((int64_t)0))) {
            v_resPtr = lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), v_resSizeIn);
        }
        (*(v_tPtr)) = ((lin_T_RtTask){ .f_fn = v_fn, .f_env = v_env, .f_res = v_resPtr, .f_resSize = v_resSizeIn, .f_resKind = v_resKind, .f_resDesc = v_resDesc, .f_panicked = false, .f_panicMsg = lin_fn_RtStrLit(((char *)NULL), ((int64_t)0)), .f_joined = false, .f_osThread = ((void *)NULL) });
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        lin_plat_gc_lock();
        lin_g_gActiveThreads += ((int)(((int64_t)1)));
        lin_plat_gc_unlock();
        void * v_handle = lin_plat_thread_spawn(((void *)(v_tPtr)));
        if (((v_handle) == NULL)) {
            lin_plat_gc_lock();
            lin_g_gActiveThreads -= ((int)(((int64_t)1)));
            lin_plat_gc_unlock();
            char * v_msg = ((char *)"lin runtime: thread spawn failed\n");
            lin_plat_write_stderr(v_msg, ((int64_t)(strlen(v_msg))), false);
            exit(((int)(((int64_t)1))));
        }
        (v_tPtr)->f_osThread = v_handle;
        _lin_b1 = v_tPtr;
    }
    lin_T_RtTask * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_task_join_val(lin_T_RtTask * v_tPtr, void * v_outRes) {
    if (((v_tPtr) == NULL)) {
        return;
    }
    {
        if ((!((v_tPtr)->f_joined))) {
            void * v_handle = (v_tPtr)->f_osThread;
            (v_tPtr)->f_joined = true;
            (v_tPtr)->f_osThread = ((void *)NULL);
            lin_plat_thread_join(v_handle);
        }
        lin_T_RtTask v_t = (*(v_tPtr));
        if ((v_t).f_panicked) {
            lin_panic((v_t).f_panicMsg);
        }
        if ((((!(((v_outRes) == NULL))) && (!((((v_t).f_res) == NULL)))) && (((int64_t)((v_t).f_resSize)) > ((int64_t)0)))) {
            memcpy(v_outRes, (v_t).f_res, (v_t).f_resSize);
        }
    }
}

static void lin_fn_GcMarkPtr(void * v_payload) {
    {
        if (((v_payload) == NULL)) {
            return;
        }
        lin_T_RtGcHeader * v_hdrPtr = ((((lin_T_RtGcHeader *)(v_payload))) - (((int64_t)1)));
        lin_T_RtGcHeader v_hdr = (*(v_hdrPtr));
        if (((v_hdr).f_marked != ((uint8_t)(((int64_t)0))))) {
            return;
        }
        (v_hdr).f_marked = ((uint8_t)(((int64_t)1)));
        (*(v_hdrPtr)) = v_hdr;
        if ((((v_hdr).f_desc) == NULL)) {
            return;
        }
        lin_T_RtTypeDesc v_d = (*((v_hdr).f_desc));
        if ((!((((v_d).f_trace) == NULL)))) {
            ((v_d).f_trace)(v_payload);
        }
        uint8_t * v_base = ((uint8_t *)(v_payload));
        int64_t v_i = ((int64_t)0);
        int64_t v_pcnt = ((int64_t)((v_d).f_ptrCount));
        while ((v_i < v_pcnt)) {
            int64_t v_off = ((int64_t)((((v_d).f_ptrOffsets)[v_i])));
            void * v_child = ((void *)NULL);
            memcpy(((void *)((&(v_child)))), ((void *)(((v_base) + (v_off)))), ((size_t)(((int64_t)sizeof(void *)))));
            lin_fn_GcMarkPtr(v_child);
            v_i += ((int64_t)1);
        }
    }
}

static void lin_fn_GcMarkElem(uint8_t * v_elem, int v_kind, lin_T_RtTypeDesc * v_desc) {
    {
        if ((v_kind == lin_c_ELEM_PTR)) {
            void * v_child = ((void *)NULL);
            memcpy(((void *)((&(v_child)))), ((void *)(v_elem)), ((size_t)(((int64_t)sizeof(void *)))));
            lin_fn_GcMarkPtr(v_child);
        } else {
            if ((v_kind == lin_c_ELEM_STR)) {
                lin_T_RtString v_s = ((lin_T_RtString){ .f_data = ((char *)NULL), .f_len = ((int64_t)0), .f_heap = ((uint8_t)0) });
                memcpy(((void *)((&(v_s)))), ((void *)(v_elem)), ((size_t)(((int64_t)sizeof(lin_T_RtString)))));
                lin_gc_mark_str(v_s);
            } else {
                if (((v_kind == lin_c_ELEM_STRUCT) && (!(((v_desc) == NULL))))) {
                    lin_T_RtTypeDesc v_d = (*(v_desc));
                    if ((!((((v_d).f_trace) == NULL)))) {
                        ((v_d).f_trace)(((void *)(v_elem)));
                    }
                    int64_t v_i = ((int64_t)0);
                    int64_t v_pcnt = ((int64_t)((v_d).f_ptrCount));
                    while ((v_i < v_pcnt)) {
                        int64_t v_off = ((int64_t)((((v_d).f_ptrOffsets)[v_i])));
                        void * v_child = ((void *)NULL);
                        memcpy(((void *)((&(v_child)))), ((void *)(((v_elem) + (v_off)))), ((size_t)(((int64_t)sizeof(void *)))));
                        lin_fn_GcMarkPtr(v_child);
                        v_i += ((int64_t)1);
                    }
                }
            }
        }
    }
}

static void * lin_fn_GcAllocRaw(lin_T_RtTypeDesc * v_desc, size_t v_payloadSize) {
    void * _lin_b1 = {0};
    {
        bool v_needLock = (((int64_t)(lin_g_gActiveThreads)) != ((int64_t)0));
        if (v_needLock) {
            lin_plat_gc_lock();
        }
        int64_t v_psz = ((int64_t)(v_payloadSize));
        if (((((((int64_t)(lin_g_gGcLiveBytes)) + v_psz) >= ((int64_t)(lin_g_gGcThreshold))) && (((int64_t)(lin_g_gActiveThreads)) == ((int64_t)0))) && (((int64_t)(lin_g_gGcInhibit)) == ((int64_t)0)))) {
            lin_fn_GcCollectLocked();
        }
        size_t v_total = ((size_t)((((int64_t)sizeof(lin_T_RtGcHeader)) + v_psz)));
        lin_T_RtGcHeader * v_hdrPtr = ((lin_T_RtGcHeader *)(calloc(((size_t)(((int64_t)1))), v_total)));
        if (((v_hdrPtr) == NULL)) {
            if (v_needLock) {
                lin_plat_gc_unlock();
            }
            char * v_msg = ((char *)"lin runtime: out of memory\n");
            lin_plat_write_stderr(v_msg, ((int64_t)(strlen(v_msg))), false);
            abort();
        }
        (*(v_hdrPtr)) = ((lin_T_RtGcHeader){ .f_next = lin_g_gGcHead, .f_desc = v_desc, .f_marked = ((uint8_t)(((int64_t)0))) });
        lin_g_gGcHead = v_hdrPtr;
        lin_g_gGcLiveBytes = ((size_t)((((int64_t)(lin_g_gGcLiveBytes)) + v_psz)));
        lin_g_gGcLiveCount = ((size_t)((((int64_t)(lin_g_gGcLiveCount)) + ((int64_t)1))));
        if (v_needLock) {
            lin_plat_gc_unlock();
        }
        _lin_b1 = ((void *)(((v_hdrPtr) + (((int64_t)1)))));
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

static lin_T_RtString lin_fn_RtStrLit(char * v_p, int64_t v_len) {
    lin_T_RtString _lin_ret = ((lin_T_RtString){ .f_data = v_p, .f_len = v_len, .f_heap = ((uint8_t)0) });
    return _lin_ret;
}

static void lin_fn_MapAllocBuckets(lin_T_RtMap * v_mPtr, int64_t v_cap) {
    {
        (v_mPtr)->f_cap = v_cap;
        (v_mPtr)->f_states = ((uint8_t *)(lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)(v_cap)))));
        (v_mPtr)->f_keys = ((uint8_t *)(lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)((((int64_t)((v_mPtr)->f_keySize)) * v_cap))))));
        if ((((int64_t)((v_mPtr)->f_valSize)) > ((int64_t)0))) {
            (v_mPtr)->f_vals = ((uint8_t *)(lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)((((int64_t)((v_mPtr)->f_valSize)) * v_cap))))));
        } else {
            (v_mPtr)->f_vals = ((uint8_t *)NULL);
        }
    }
}

static void lin_fn_MapRehash(lin_T_RtMap * v_mPtr, int64_t v_newCap) {
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtMap v_m = (*(v_mPtr));
        uint8_t * v_oldStates = (v_m).f_states;
        uint8_t * v_oldKeys = (v_m).f_keys;
        uint8_t * v_oldVals = (v_m).f_vals;
        int64_t v_oldCap = (v_m).f_cap;
        int64_t v_ksz = ((int64_t)((v_m).f_keySize));
        int64_t v_vsz = ((int64_t)((v_m).f_valSize));
        lin_fn_MapAllocBuckets(v_mPtr, v_newCap);
        v_m = (*(v_mPtr));
        (v_m).f_len = ((int64_t)0);
        (*(v_mPtr)) = v_m;
        int64_t v_i = ((int64_t)0);
        while ((v_i < v_oldCap)) {
            if ((((v_oldStates)[v_i]) == ((uint8_t)(((int64_t)1))))) {
                void * v_k = ((void *)(((v_oldKeys) + ((v_ksz * v_i)))));
                void * _lin_b1 = {0};
                if ((v_vsz > ((int64_t)0))) {
                    _lin_b1 = ((void *)(((v_oldVals) + ((v_vsz * v_i)))));
                } else {
                    _lin_b1 = ((void *)NULL);
                }
                void * v_v = _lin_b1;
                lin_map_set(v_mPtr, v_k, v_v);
            }
            v_i += ((int64_t)1);
        }
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
    }
}

static int64_t lin_fn_MapFind(lin_T_RtMap * v_mPtr, void * v_key) {
    int64_t _lin_b1 = {0};
    {
        lin_T_RtMap v_m = (*(v_mPtr));
        uint64_t v_mask = ((uint64_t)(((v_m).f_cap - ((int64_t)1))));
        uint64_t v_idx = (((v_m).f_hash)(v_key) & v_mask);
        int64_t v_ksz = ((int64_t)((v_m).f_keySize));
        int64_t v_step = ((int64_t)0);
        while ((v_step < (v_m).f_cap)) {
            int64_t v_slot = ((int64_t)(((v_idx + ((uint64_t)(v_step))) & v_mask)));
            uint8_t v_st = (((v_m).f_states)[v_slot]);
            if ((v_st == ((uint8_t)(((int64_t)0))))) {
                int64_t _lin_ret = (-((int64_t)1));
                return _lin_ret;
            }
            if (((v_st == ((uint8_t)(((int64_t)1)))) && ((v_m).f_eq)(((void *)((((v_m).f_keys) + ((v_ksz * v_slot))))), v_key))) {
                int64_t _lin_ret = v_slot;
                return _lin_ret;
            }
            v_step += ((int64_t)1);
        }
        _lin_b1 = (-((int64_t)1));
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

static void lin_fn_GcCollectLocked(void) {
    {
        lin_T_RtGcRootFrame * v_fPtr = lin_gc_top_frame;
        while ((!(((v_fPtr) == NULL)))) {
            lin_T_RtGcRootFrame v_f = (*(v_fPtr));
            if (((!((((v_f).f_tracedFn) == NULL))) && (!((((v_f).f_tracedAddr) == NULL))))) {
                ((v_f).f_tracedFn)((v_f).f_tracedAddr);
            }
            int64_t v_i = ((int64_t)0);
            int64_t v_cnt = ((int64_t)((v_f).f_count));
            while ((v_i < v_cnt)) {
                void * * v_slotPtr = (((v_f).f_slots)[v_i]);
                if ((!(((v_slotPtr) == NULL)))) {
                    lin_fn_GcMarkPtr((*(v_slotPtr)));
                }
                v_i += ((int64_t)1);
            }
            v_fPtr = (v_f).f_prev;
        }
        lin_fn_DeferMarkGcEntries();
        lin_T_RtGcHeader * v_prev = ((lin_T_RtGcHeader *)NULL);
        lin_T_RtGcHeader * v_cur = lin_g_gGcHead;
        int64_t v_keptBytes = ((int64_t)0);
        int64_t v_keptCount = ((int64_t)0);
        while ((!(((v_cur) == NULL)))) {
            lin_T_RtGcHeader v_hdr = (*(v_cur));
            lin_T_RtGcHeader * v_nxt = (v_hdr).f_next;
            if (((v_hdr).f_marked == ((uint8_t)(((int64_t)0))))) {
                if (((v_prev) == NULL)) {
                    lin_g_gGcHead = v_nxt;
                } else {
                    (v_prev)->f_next = v_nxt;
                }
                free(((void *)(v_cur)));
            } else {
                (v_cur)->f_marked = ((uint8_t)(((int64_t)0)));
                if ((!((((v_hdr).f_desc) == NULL)))) {
                    v_keptBytes += ((int64_t)(((v_hdr).f_desc)->f_size));
                }
                v_keptCount += ((int64_t)1);
                v_prev = v_cur;
            }
            v_cur = v_nxt;
        }
        lin_g_gGcLiveBytes = ((size_t)(v_keptBytes));
        lin_g_gGcLiveCount = ((size_t)(v_keptCount));
        int64_t v_nextThreshold = (v_keptBytes * ((int64_t)2));
        if ((v_nextThreshold < (((int64_t)512) * ((int64_t)1024)))) {
            v_nextThreshold = (((int64_t)512) * ((int64_t)1024));
        }
        lin_g_gGcThreshold = ((size_t)(v_nextThreshold));
    }
}

static void lin_fn_DeferCleanupThread(void) {
    {
        uint8_t * v_inlinePtr = ((uint8_t *)((lin_g_gDeferInline).data));
        if (((!(((lin_g_gDeferBuf) == NULL))) && (((int64_t)(uintptr_t)(lin_g_gDeferBuf)) != ((int64_t)(uintptr_t)(v_inlinePtr))))) {
            free(((void *)(lin_g_gDeferBuf)));
        }
        lin_fn_DeferResetThread();
    }
}

static void lin_fn_TestFailCstr(char * v_msg) {
    lin_test_fail(lin_fn_RtStrLit(v_msg, ((int64_t)(strlen(v_msg)))));
}

static bool lin_fn_RtStrEq(lin_T_RtString v_a, lin_T_RtString v_b) {
    if (((v_a).f_len != (v_b).f_len)) {
        bool _lin_ret = false;
        return _lin_ret;
    }
    if ((((v_a).f_len == ((int64_t)0)) || (((int64_t)(uintptr_t)((v_a).f_data)) == ((int64_t)(uintptr_t)((v_b).f_data))))) {
        bool _lin_ret = true;
        return _lin_ret;
    }
    bool _lin_b1 = {0};
    {
        if (((v_a).f_len <= ((int64_t)32))) {
            uint8_t * v_pa = ((uint8_t *)((v_a).f_data));
            uint8_t * v_pb = ((uint8_t *)((v_b).f_data));
            int64_t v_i = ((int64_t)0);
            while ((v_i < (v_a).f_len)) {
                if ((((v_pa)[v_i]) != ((v_pb)[v_i]))) {
                    bool _lin_ret = false;
                    return _lin_ret;
                }
                v_i += ((int64_t)1);
            }
            bool _lin_ret = true;
            return _lin_ret;
        }
        _lin_b1 = (memcmp(((void *)((v_a).f_data)), ((void *)((v_b).f_data)), ((size_t)((v_a).f_len))) == ((int)0));
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

static char * lin_fn_GcAllocRawBytes(int64_t v_sz) {
    char * _lin_ret = ((char *)(lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)(v_sz)))));
    return _lin_ret;
}

static lin_T_RtString lin_fn_RtStrHeap(char * v_p, int64_t v_len) {
    lin_T_RtString _lin_ret = ((lin_T_RtString){ .f_data = v_p, .f_len = v_len, .f_heap = ((uint8_t)1) });
    return _lin_ret;
}

static void lin_fn_WinWriteHandleRaw(int v_stdId, char * v_data, int64_t v_len, bool v_nl) {
    {
        fflush(((void *)NULL));
        void * v_h = GetStdHandle(v_stdId);
        uint32_t v_mode = ((uint32_t)(((int64_t)0)));
        bool v_isConsole = (GetConsoleMode(v_h, (&(v_mode))) != ((int)(((int64_t)0))));
        if (v_isConsole) {
            if (((!(((v_data) == NULL))) && (v_len > ((int64_t)0)))) {
                int v_wlen = MultiByteToWideChar(((uint32_t)(((int64_t)65001))), ((uint32_t)(((int64_t)0))), v_data, ((int)(v_len)), ((uint16_t *)NULL), ((int)(((int64_t)0))));
                if ((v_wlen > ((int)(((int64_t)0))))) {
                    lin_Arr_U16_512 v_stackBuf = ((lin_Arr_U16_512){0});
                    uint16_t * v_wbuf = ((uint16_t *)((v_stackBuf).data));
                    bool v_heapAlloc = false;
                    if ((v_wlen > ((int)(((int64_t)512))))) {
                        v_wbuf = ((uint16_t *)(calloc(((size_t)(v_wlen)), ((size_t)(((int64_t)2))))));
                        v_heapAlloc = true;
                    }
                    if ((!(((v_wbuf) == NULL)))) {
                        int v_conv = MultiByteToWideChar(((uint32_t)(((int64_t)65001))), ((uint32_t)(((int64_t)0))), v_data, ((int)(v_len)), v_wbuf, v_wlen);
                        if ((v_conv > ((int)(((int64_t)0))))) {
                            uint32_t v_written = ((uint32_t)(((int64_t)0)));
                            WriteConsoleW(v_h, v_wbuf, ((uint32_t)(v_conv)), (&(v_written)), ((void *)NULL));
                        }
                        if (v_heapAlloc) {
                            free(((void *)(v_wbuf)));
                        }
                    }
                }
            }
            if (v_nl) {
                uint16_t v_wnl = ((uint16_t)(((int64_t)10)));
                uint32_t v_written = ((uint32_t)(((int64_t)0)));
                WriteConsoleW(v_h, (&(v_wnl)), ((uint32_t)(((int64_t)1))), (&(v_written)), ((void *)NULL));
            }
            return;
        }
        if (((!(((v_data) == NULL))) && (v_len > ((int64_t)0)))) {
            int64_t v_off = ((int64_t)0);
            while ((v_off < v_len)) {
                int64_t v_rem = (v_len - v_off);
                uint32_t _lin_b1 = {0};
                if ((v_rem > ((int64_t)65536))) {
                    _lin_b1 = ((uint32_t)(((int64_t)65536)));
                } else {
                    _lin_b1 = ((uint32_t)(v_rem));
                }
                uint32_t v_chunk = _lin_b1;
                uint32_t v_written = ((uint32_t)(((int64_t)0)));
                int v_ok = WriteFile(v_h, ((void *)(((v_data) + (v_off)))), v_chunk, (&(v_written)), ((void *)NULL));
                if (((v_ok == ((int)(((int64_t)0)))) || (v_written == ((uint32_t)(((int64_t)0)))))) {
                    break;
                }
                v_off += ((int64_t)(v_written));
            }
        }
        if (v_nl) {
            uint8_t v_nlByte = ((uint8_t)(((int64_t)10)));
            uint32_t v_written = ((uint32_t)(((int64_t)0)));
            WriteFile(v_h, ((void *)((&(v_nlByte)))), ((uint32_t)(((int64_t)1))), (&(v_written)), ((void *)NULL));
        }
    }
}

static bool lin_fn_PlatReadStdinByte(uint8_t * v_outByte) {
    bool _lin_b1 = {0};
    {
        void * v_h = GetStdHandle(((int)((-(((int64_t)10))))));
        uint32_t v_got = ((uint32_t)(((int64_t)0)));
        int v_ok = ReadFile(v_h, ((void *)(v_outByte)), ((uint32_t)(((int64_t)1))), (&(v_got)), ((void *)NULL));
        _lin_b1 = ((v_ok != ((int)(((int64_t)0)))) && (v_got == ((uint32_t)(((int64_t)1)))));
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

static int64_t lin_fn_PlatReadStdinExact(uint8_t * v_buf, int64_t v_n) {
    int64_t _lin_b1 = {0};
    {
        void * v_h = GetStdHandle(((int)((-(((int64_t)10))))));
        int64_t v_off = ((int64_t)0);
        while ((v_off < v_n)) {
            int64_t v_rem = (v_n - v_off);
            uint32_t _lin_b2 = {0};
            if ((v_rem > ((int64_t)65536))) {
                _lin_b2 = ((uint32_t)(((int64_t)65536)));
            } else {
                _lin_b2 = ((uint32_t)(v_rem));
            }
            uint32_t v_chunk = _lin_b2;
            uint32_t v_got = ((uint32_t)(((int64_t)0)));
            int v_ok = ReadFile(v_h, ((void *)(((v_buf) + (v_off)))), v_chunk, (&(v_got)), ((void *)NULL));
            if (((v_ok == ((int)(((int64_t)0)))) || (v_got == ((uint32_t)(((int64_t)0)))))) {
                break;
            }
            v_off += ((int64_t)(v_got));
        }
        _lin_b1 = v_off;
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

static void lin_fn_PlatInitConsoleUtf8(void) {
    {
        if ((!(lin_g_gConsoleCpSaved))) {
            lin_g_gSavedConsoleOutCp = GetConsoleOutputCP();
            lin_g_gSavedConsoleCp = GetConsoleCP();
            lin_g_gConsoleCpSaved = true;
            atexit(((lin_CF_CFunc_Fn__Unit)lin_fn_WinRestoreConsoleUtf8));
        }
        SetConsoleCP(((uint32_t)(((int64_t)65001))));
        SetConsoleOutputCP(((uint32_t)(((int64_t)65001))));
    }
}

static void lin_fn_ListPushRtString(lin_T_RtList * v_lPtr, lin_T_RtString v_s) {
    {
        lin_T_RtList v_l = (*(v_lPtr));
        lin_list_ensure(v_lPtr, ((v_l).f_len + ((int64_t)1)));
        v_l = (*(v_lPtr));
        lin_T_RtString * v_slot = ((((lin_T_RtString *)((v_l).f_data))) + ((v_l).f_len));
        (*(v_slot)) = v_s;
        (v_l).f_len += ((int64_t)1);
        (*(v_lPtr)) = v_l;
    }
}

static bool lin_fn_IsDotOrDotDot(char * v_name) {
    bool _lin_b1 = {0};
    {
        uint8_t v_c0 = ((uint8_t)(((v_name)[((int64_t)0)])));
        if ((v_c0 != ((uint8_t)46u))) {
            bool _lin_ret = false;
            return _lin_ret;
        }
        uint8_t v_c1 = ((uint8_t)(((v_name)[((int64_t)1)])));
        if ((v_c1 == ((uint8_t)(((int64_t)0))))) {
            bool _lin_ret = true;
            return _lin_ret;
        }
        _lin_b1 = ((v_c1 == ((uint8_t)46u)) && (((uint8_t)(((v_name)[((int64_t)2)]))) == ((uint8_t)(((int64_t)0)))));
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

static void lin_fn_PlatSortRtStrings(lin_T_RtString * v_arr, int64_t v_count) {
    if ((v_count <= ((int64_t)1))) {
        return;
    }
    {
        int64_t v_gap = ((v_count) / (((int64_t)2)));
        while ((v_gap > ((int64_t)0))) {
            int64_t v_i = v_gap;
            while ((v_i < v_count)) {
                lin_T_RtString v_tmp = (*(((v_arr) + (v_i))));
                int64_t v_j = v_i;
                while (((v_j >= v_gap) && (lin_fn_PlatCmpRtStr((*(((v_arr) + ((v_j - v_gap))))), v_tmp) > ((int)(((int64_t)0)))))) {
                    (*(((v_arr) + (v_j)))) = (*(((v_arr) + ((v_j - v_gap)))));
                    v_j -= v_gap;
                }
                (*(((v_arr) + (v_j)))) = v_tmp;
                v_i += ((int64_t)1);
            }
            v_gap /= ((int64_t)2);
        }
    }
}

static void lin_fn_PlatMkdirSingle(char * v_path) {
    {
        CreateDirectoryA(v_path, ((void *)NULL));
    }
}

static uint32_t lin_fn_WinThreadEntry(void * v_arg) {
    lin_rt_task_run_and_cleanup(v_arg);
    uint32_t _lin_ret = ((uint32_t)(((int64_t)0)));
    return _lin_ret;
}

static void lin_fn_SbGrow(lin_T_RtStringBuilder * v_sbPtr, int64_t v_extra) {
    {
        lin_T_RtStringBuilder v_sb = (*(v_sbPtr));
        if (((((v_sb).f_len + v_extra) + ((int64_t)1)) <= (v_sb).f_cap)) {
            return;
        }
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        int64_t v_ncap = ((v_sb).f_cap * ((int64_t)2));
        while ((v_ncap < (((v_sb).f_len + v_extra) + ((int64_t)1)))) {
            v_ncap *= ((int64_t)2);
        }
        char * v_nbuf = lin_fn_GcAllocRawBytes(v_ncap);
        if (((v_sb).f_len > ((int64_t)0))) {
            memcpy(((void *)(v_nbuf)), ((void *)((v_sb).f_data)), ((size_t)((v_sb).f_len)));
        }
        (v_sb).f_data = v_nbuf;
        (v_sb).f_cap = v_ncap;
        (*(v_sbPtr)) = v_sb;
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
    }
}

static void lin_fn_SbAppendCstrLen(lin_T_RtStringBuilder * v_sbPtr, char * v_p, int64_t v_len) {
    if ((v_len <= ((int64_t)0))) {
        return;
    }
    {
        lin_fn_SbGrow(v_sbPtr, v_len);
        lin_T_RtStringBuilder v_sb = (*(v_sbPtr));
        memcpy(((void *)((((v_sb).f_data) + ((v_sb).f_len)))), ((void *)(v_p)), ((size_t)(v_len)));
        (v_sb).f_len += v_len;
        (*(v_sbPtr)) = v_sb;
    }
}

static void lin_fn_NotifyChanWaiters(lin_T_RtChannel * v_chPtr) {
    {
        lin_T_RtChanWaitNode * v_w = (v_chPtr)->f_waiters;
        while ((!(((v_w) == NULL)))) {
            lin_T_RtSelectSignal * v_sig = (v_w)->f_sig;
            if ((!(((v_sig) == NULL)))) {
                lin_plat_mutex_lock((v_sig)->f_lock);
                (v_sig)->f_notified = true;
                lin_plat_cond_signal((v_sig)->f_cond);
                lin_plat_mutex_unlock((v_sig)->f_lock);
            }
            v_w = (v_w)->f_next;
        }
    }
}

static lin_T_RtSelectSignal * lin_fn_EnsureSelectSignal(void) {
    lin_T_RtSelectSignal * _lin_b1 = {0};
    {
        lin_T_RtSelectSignal * v_sig = (&(lin_g_gSelectSignal));
        if ((!((v_sig)->f_inited))) {
            (v_sig)->f_lock = lin_plat_mutex_create();
            (v_sig)->f_cond = lin_plat_cond_create();
            (v_sig)->f_notified = false;
            (v_sig)->f_inited = true;
        }
        _lin_b1 = v_sig;
    }
    lin_T_RtSelectSignal * _lin_ret = _lin_b1;
    return _lin_ret;
}

static int64_t lin_fn_SelectRunWithBufs(lin_T_RtSelectCase * v_casesPtr, int64_t v_count, bool v_hasDefault, bool * v_outOk, lin_T_RtChannel * * v_uniqChans, lin_T_RtChanWaitNode * v_waitNodes) {
    int64_t _lin_b1 = {0};
    {
        int64_t v_uniqCount = ((int64_t)0);
        int64_t v_ci = ((int64_t)0);
        while ((v_ci < v_count)) {
            lin_T_RtSelectCase v_c = ((v_casesPtr)[v_ci]);
            if ((((v_c).f_kind != ((int)(((int64_t)0)))) && (!((((v_c).f_ch) == NULL))))) {
                bool v_seen = false;
                int64_t v_ui = ((int64_t)0);
                while ((v_ui < v_uniqCount)) {
                    if ((((int64_t)(uintptr_t)(((v_uniqChans)[v_ui]))) == ((int64_t)(uintptr_t)((v_c).f_ch)))) {
                        v_seen = true;
                        break;
                    }
                    v_ui += ((int64_t)1);
                }
                if ((!(v_seen))) {
                    ((v_uniqChans)[v_uniqCount]) = (v_c).f_ch;
                    v_uniqCount += ((int64_t)1);
                }
            }
            v_ci += ((int64_t)1);
        }
        if ((v_uniqCount == ((int64_t)0))) {
            if ((!(((v_outOk) == NULL)))) {
                (*(v_outOk)) = false;
            }
            if (v_hasDefault) {
                int64_t _lin_ret = (-((int64_t)1));
                return _lin_ret;
            }
            lin_T_RtSelectSignal * v_sig = lin_fn_EnsureSelectSignal();
            lin_plat_mutex_lock((v_sig)->f_lock);
            (v_sig)->f_notified = false;
            while ((!((v_sig)->f_notified))) {
                lin_plat_cond_wait((v_sig)->f_cond, (v_sig)->f_lock);
            }
            lin_plat_mutex_unlock((v_sig)->f_lock);
            int64_t _lin_ret = (-((int64_t)1));
            return _lin_ret;
        }
        int64_t v_si = ((int64_t)1);
        while ((v_si < v_uniqCount)) {
            lin_T_RtChannel * v_key = ((v_uniqChans)[v_si]);
            int64_t v_sj = (v_si - ((int64_t)1));
            while (((v_sj >= ((int64_t)0)) && (((int64_t)(uintptr_t)(((v_uniqChans)[v_sj]))) > ((int64_t)(uintptr_t)(v_key))))) {
                ((v_uniqChans)[(v_sj + ((int64_t)1))]) = ((v_uniqChans)[v_sj]);
                v_sj -= ((int64_t)1);
            }
            ((v_uniqChans)[(v_sj + ((int64_t)1))]) = v_key;
            v_si += ((int64_t)1);
        }
        lin_g_gSelectRng = ((lin_g_gSelectRng * ((uint64_t)6364136223846793005ULL)) + ((uint64_t)1442695040888963407ULL));
        int64_t v_startOff = ((((int64_t)(((lin_g_gSelectRng >> ((int64_t)16)) & ((uint64_t)0x7FFFFFFFFFFFFFFFULL))))) % (v_count));
        lin_T_RtSelectSignal * v_sig = lin_fn_EnsureSelectSignal();
        while (true) {
            int64_t v_li = ((int64_t)0);
            while ((v_li < v_uniqCount)) {
                lin_plat_chan_lock((((v_uniqChans)[v_li]))->f_osSync);
                v_li += ((int64_t)1);
            }
            int64_t v_k = ((int64_t)0);
            while ((v_k < v_count)) {
                int64_t v_idx = (((v_startOff + v_k)) % (v_count));
                lin_T_RtSelectCase v_c = ((v_casesPtr)[v_idx]);
                if ((((v_c).f_kind == ((int)(((int64_t)1)))) && (!((((v_c).f_ch) == NULL))))) {
                    lin_T_RtChannel v_ch = (*((v_c).f_ch));
                    if (((v_ch).f_count > ((int64_t)0))) {
                        int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
                        if (((!((((v_c).f_valPtr) == NULL))) && (v_esz > ((int64_t)0)))) {
                            memcpy((v_c).f_valPtr, ((void *)((((v_ch).f_buf) + ((v_esz * (v_ch).f_head))))), (v_ch).f_elemSize);
                        }
                        (v_ch).f_head = ((((v_ch).f_head + ((int64_t)1))) % ((v_ch).f_cap));
                        (v_ch).f_count -= ((int64_t)1);
                        (*((v_c).f_ch)) = v_ch;
                        lin_plat_chan_signal_not_full((v_ch).f_osSync);
                        lin_fn_NotifyChanWaiters((v_c).f_ch);
                        lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
                        if ((!(((v_outOk) == NULL)))) {
                            (*(v_outOk)) = true;
                        }
                        int64_t _lin_ret = v_idx;
                        return _lin_ret;
                    } else {
                        if ((v_ch).f_closed) {
                            if (((!((((v_c).f_valPtr) == NULL))) && (((int64_t)((v_ch).f_elemSize)) > ((int64_t)0)))) {
                                memset((v_c).f_valPtr, ((int)(((int64_t)0))), (v_ch).f_elemSize);
                            }
                            lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
                            if ((!(((v_outOk) == NULL)))) {
                                (*(v_outOk)) = false;
                            }
                            int64_t _lin_ret = v_idx;
                            return _lin_ret;
                        }
                    }
                } else {
                    if ((((v_c).f_kind == ((int)(((int64_t)2)))) && (!((((v_c).f_ch) == NULL))))) {
                        lin_T_RtChannel v_ch = (*((v_c).f_ch));
                        if ((v_ch).f_closed) {
                            lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
                            if ((!(((v_outOk) == NULL)))) {
                                (*(v_outOk)) = false;
                            }
                            int64_t _lin_ret = v_idx;
                            return _lin_ret;
                        } else {
                            if (((v_ch).f_count < (v_ch).f_cap)) {
                                int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
                                int64_t v_tail = ((((v_ch).f_head + (v_ch).f_count)) % ((v_ch).f_cap));
                                if (((!((((v_c).f_valPtr) == NULL))) && (v_esz > ((int64_t)0)))) {
                                    memcpy(((void *)((((v_ch).f_buf) + ((v_esz * v_tail))))), (v_c).f_valPtr, (v_ch).f_elemSize);
                                }
                                (v_ch).f_count += ((int64_t)1);
                                (*((v_c).f_ch)) = v_ch;
                                lin_plat_chan_signal_not_empty((v_ch).f_osSync);
                                lin_fn_NotifyChanWaiters((v_c).f_ch);
                                lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
                                if ((!(((v_outOk) == NULL)))) {
                                    (*(v_outOk)) = true;
                                }
                                int64_t _lin_ret = v_idx;
                                return _lin_ret;
                            }
                        }
                    }
                }
                v_k += ((int64_t)1);
            }
            if (v_hasDefault) {
                lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
                if ((!(((v_outOk) == NULL)))) {
                    (*(v_outOk)) = false;
                }
                int64_t _lin_ret = (-((int64_t)1));
                return _lin_ret;
            }
            lin_plat_mutex_lock((v_sig)->f_lock);
            (v_sig)->f_notified = false;
            lin_plat_mutex_unlock((v_sig)->f_lock);
            int64_t v_wi = ((int64_t)0);
            while ((v_wi < v_uniqCount)) {
                ((v_waitNodes)[v_wi]) = ((lin_T_RtChanWaitNode){ .f_sig = v_sig, .f_next = (((v_uniqChans)[v_wi]))->f_waiters });
                (((v_uniqChans)[v_wi]))->f_waiters = (&(((v_waitNodes)[v_wi])));
                v_wi += ((int64_t)1);
            }
            lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
            lin_plat_mutex_lock((v_sig)->f_lock);
            while ((!((v_sig)->f_notified))) {
                lin_plat_cond_wait((v_sig)->f_cond, (v_sig)->f_lock);
            }
            lin_plat_mutex_unlock((v_sig)->f_lock);
            int64_t v_ri = ((int64_t)0);
            while ((v_ri < v_uniqCount)) {
                lin_plat_chan_lock((((v_uniqChans)[v_ri]))->f_osSync);
                lin_T_RtChanWaitNode * v_prev = ((lin_T_RtChanWaitNode *)NULL);
                lin_T_RtChanWaitNode * v_cur = (((v_uniqChans)[v_ri]))->f_waiters;
                lin_T_RtChanWaitNode * v_target = (&(((v_waitNodes)[v_ri])));
                while ((!(((v_cur) == NULL)))) {
                    if ((((int64_t)(uintptr_t)(v_cur)) == ((int64_t)(uintptr_t)(v_target)))) {
                        if (((v_prev) == NULL)) {
                            (((v_uniqChans)[v_ri]))->f_waiters = (v_cur)->f_next;
                        } else {
                            (v_prev)->f_next = (v_cur)->f_next;
                        }
                        break;
                    }
                    v_prev = v_cur;
                    v_cur = (v_cur)->f_next;
                }
                v_ri += ((int64_t)1);
            }
            lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
        }
        _lin_b1 = (-((int64_t)1));
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

static void lin_fn_DeferResetThread(void) {
    {
        lin_g_gDeferBuf = ((uint8_t *)NULL);
        lin_g_gDeferCap = ((size_t)(((int64_t)0)));
        lin_g_gDeferUsed = ((size_t)(((int64_t)0)));
        lin_g_gDeferTopOff = ((size_t)(((int64_t)0)));
    }
}

static void lin_fn_LinTaskRecoverTramp(void * v_rawTask) {
    {
        lin_T_RtTask v_t = (*(((lin_T_RtTask *)(v_rawTask))));
        ((v_t).f_fn)((v_t).f_env, (v_t).f_res);
    }
}

static void lin_fn_DeferMarkGcEntries(void) {
    {
        if (((lin_g_gDeferBuf) == NULL)) {
            return;
        }
        int64_t v_off = ((int64_t)(lin_g_gDeferTopOff));
        while ((v_off != ((int64_t)0))) {
            lin_T_RtDeferEntry v_de = (*(((lin_T_RtDeferEntry *)(((lin_g_gDeferBuf) + (v_off))))));
            if (((!((((v_de).f_trace) == NULL))) && (((int64_t)((v_de).f_envSize)) > ((int64_t)0)))) {
                ((v_de).f_trace)(((void *)(((((lin_g_gDeferBuf) + (v_off))) + (((int64_t)sizeof(lin_T_RtDeferEntry)))))));
            }
            v_off = ((int64_t)((v_de).f_prevTopOff));
        }
    }
}

static void lin_fn_WinRestoreConsoleUtf8(void) {
    {
        if (lin_g_gConsoleCpSaved) {
            if ((lin_g_gSavedConsoleOutCp != ((uint32_t)(((int64_t)0))))) {
                SetConsoleOutputCP(lin_g_gSavedConsoleOutCp);
            }
            if ((lin_g_gSavedConsoleCp != ((uint32_t)(((int64_t)0))))) {
                SetConsoleCP(lin_g_gSavedConsoleCp);
            }
        }
    }
}

static int lin_fn_PlatCmpRtStr(lin_T_RtString v_a, lin_T_RtString v_b) {
    int _lin_b1 = {0};
    {
        int64_t _lin_b2 = {0};
        if (((v_a).f_len < (v_b).f_len)) {
            _lin_b2 = (v_a).f_len;
        } else {
            _lin_b2 = (v_b).f_len;
        }
        int64_t v_minLen = _lin_b2;
        if ((((v_minLen > ((int64_t)0)) && (!((((v_a).f_data) == NULL)))) && (!((((v_b).f_data) == NULL))))) {
            int v_cmp = memcmp(((void *)((v_a).f_data)), ((void *)((v_b).f_data)), ((size_t)(v_minLen)));
            if ((v_cmp != ((int)(((int64_t)0))))) {
                int _lin_ret = v_cmp;
                return _lin_ret;
            }
        }
        if (((v_a).f_len < (v_b).f_len)) {
            int _lin_ret = ((int)((-(((int64_t)1)))));
            return _lin_ret;
        }
        if (((v_a).f_len > (v_b).f_len)) {
            int _lin_ret = ((int)(((int64_t)1)));
            return _lin_ret;
        }
        _lin_b1 = ((int)(((int64_t)0)));
    }
    int _lin_ret = _lin_b1;
    return _lin_ret;
}

static void lin_fn_SelectUnlockAll(lin_T_RtChannel * * v_uniqChans, int64_t v_uniqCount) {
    {
        int64_t v_i = (v_uniqCount - ((int64_t)1));
        while ((v_i >= ((int64_t)0))) {
            lin_plat_chan_unlock((((v_uniqChans)[v_i]))->f_osSync);
            v_i -= ((int64_t)1);
        }
    }
}

#elif defined(__APPLE__)
#if defined(__aarch64__) || defined(__arm64__)
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

typedef struct lin_T_RtUnixChanSync lin_T_RtUnixChanSync;
typedef struct lin_T_RtTypeDesc lin_T_RtTypeDesc;
typedef struct lin_T_RtGcRootFrame lin_T_RtGcRootFrame;
typedef struct lin_T_RtGcHeader lin_T_RtGcHeader;
typedef struct lin_T_RtDeferEntry lin_T_RtDeferEntry;
typedef struct lin_T_RtString lin_T_RtString;
typedef struct lin_T_RtStringBuilder lin_T_RtStringBuilder;
typedef struct lin_T_RtList lin_T_RtList;
typedef struct lin_T_RtSlice lin_T_RtSlice;
typedef struct lin_T_RtMap lin_T_RtMap;
typedef struct lin_T_RtMutex lin_T_RtMutex;
typedef struct lin_T_RtSelectSignal lin_T_RtSelectSignal;
typedef struct lin_T_RtChanWaitNode lin_T_RtChanWaitNode;
typedef struct lin_T_RtSelectCase lin_T_RtSelectCase;
typedef struct lin_T_RtChannel lin_T_RtChannel;
typedef struct lin_T_RtTask lin_T_RtTask;
typedef struct lin_E_AttrTarget lin_E_AttrTarget;
typedef struct lin_E_TargetOS lin_E_TargetOS;
typedef struct lin_E_TargetArch lin_E_TargetArch;
typedef struct lin_E_BuildMode lin_E_BuildMode;
typedef struct lin_E_Ordering lin_E_Ordering;
typedef struct lin_E_ChanSendError lin_E_ChanSendError;
typedef struct lin_E_TrySend lin_E_TrySend;
typedef void (*lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)(void *);
typedef uint64_t (*lin_CF_CFunc_Fn_RawPtr__CVoid__U64)(void *);
typedef bool (*lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool)(void *, void *);
typedef void (*lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Unit)(void *, void *);
typedef void (*lin_CF_CFunc_Fn__Unit)(void);
typedef void * (*lin_CF_CFunc_Fn_RawPtr__CVoid__RawPtr__CVoid)(void *);

typedef struct { uint64_t data[8]; } lin_Arr_U64_8;
typedef struct { uint8_t data[4096]; } lin_Arr_U8_4096;
typedef struct { uint64_t data[4]; } lin_Arr_U64_4;
typedef struct { char data[128]; } lin_Arr_CChar_128;
typedef struct { char data[512]; } lin_Arr_CChar_512;
typedef struct { int64_t data[2]; } lin_Arr_I64_2;
typedef struct { char data[32]; } lin_Arr_CChar_32;
typedef struct { char data[64]; } lin_Arr_CChar_64;
typedef struct { char data[4]; } lin_Arr_CChar_4;
typedef struct { lin_T_RtChannel * data[64]; } lin_Arr_RawPtr__RtChannel_64;
struct lin_T_RtUnixChanSync {
    lin_Arr_U64_8 f_mu;
    lin_Arr_U64_8 f_notEmpty;
    lin_Arr_U64_8 f_notFull;
};
struct lin_T_RtTypeDesc {
    char * f_name;
    size_t f_size;
    size_t f_ptrCount;
    size_t * f_ptrOffsets;
    lin_CF_CFunc_Fn_RawPtr__CVoid__Unit f_trace;
};
struct lin_T_RtGcRootFrame {
    lin_T_RtGcRootFrame * f_prev;
    size_t f_count;
    void * * * f_slots;
    void * f_tracedAddr;
    lin_CF_CFunc_Fn_RawPtr__CVoid__Unit f_tracedFn;
};
struct lin_T_RtGcHeader {
    lin_T_RtGcHeader * f_next;
    lin_T_RtTypeDesc * f_desc;
    uint8_t f_marked;
};
struct lin_T_RtDeferEntry {
    lin_CF_CFunc_Fn_RawPtr__CVoid__Unit f_fn;
    lin_CF_CFunc_Fn_RawPtr__CVoid__Unit f_trace;
    size_t f_prevTopOff;
    size_t f_prevUsed;
    size_t f_envSize;
    size_t f_pad;
};
struct lin_T_RtString {
    char * f_data;
    int64_t f_len;
    uint8_t f_heap;
};
struct lin_T_RtStringBuilder {
    char * f_data;
    int64_t f_len;
    int64_t f_cap;
};
struct lin_T_RtList {
    void * f_data;
    int64_t f_len;
    int64_t f_cap;
    size_t f_elemSize;
    int f_elemKind;
    lin_T_RtTypeDesc * f_elemDesc;
};
struct lin_T_RtSlice {
    void * f_data;
    int64_t f_len;
};
struct lin_T_RtMap {
    uint8_t * f_states;
    uint8_t * f_keys;
    uint8_t * f_vals;
    int64_t f_len;
    int64_t f_cap;
    size_t f_keySize;
    size_t f_valSize;
    lin_CF_CFunc_Fn_RawPtr__CVoid__U64 f_hash;
    lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool f_eq;
    int f_keyKind;
    lin_T_RtTypeDesc * f_keyDesc;
    int f_valKind;
    lin_T_RtTypeDesc * f_valDesc;
};
struct lin_T_RtMutex {
    void * f_val;
    size_t f_valSize;
    int f_valKind;
    lin_T_RtTypeDesc * f_valDesc;
    void * f_osLock;
};
struct lin_T_RtSelectSignal {
    void * f_lock;
    void * f_cond;
    bool f_notified;
    bool f_inited;
};
struct lin_T_RtChanWaitNode {
    lin_T_RtSelectSignal * f_sig;
    lin_T_RtChanWaitNode * f_next;
};
struct lin_T_RtSelectCase {
    lin_T_RtChannel * f_ch;
    int f_kind;
    void * f_valPtr;
};
struct lin_T_RtChannel {
    uint8_t * f_buf;
    int64_t f_cap;
    int64_t f_head;
    int64_t f_count;
    size_t f_elemSize;
    int f_elemKind;
    lin_T_RtTypeDesc * f_elemDesc;
    bool f_closed;
    void * f_osSync;
    lin_T_RtChanWaitNode * f_waiters;
};
struct lin_T_RtTask {
    lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Unit f_fn;
    void * f_env;
    void * f_res;
    size_t f_resSize;
    int f_resKind;
    lin_T_RtTypeDesc * f_resDesc;
    bool f_panicked;
    lin_T_RtString f_panicMsg;
    bool f_joined;
    void * f_osThread;
};
struct lin_E_AttrTarget {
    int32_t tag;
};
struct lin_E_TargetOS {
    int32_t tag;
};
struct lin_E_TargetArch {
    int32_t tag;
};
struct lin_E_BuildMode {
    int32_t tag;
};
struct lin_E_Ordering {
    int32_t tag;
};
struct lin_E_ChanSendError {
    int32_t tag;
};
struct lin_E_TrySend {
    int32_t tag;
};

typedef struct { lin_T_RtChanWaitNode data[64]; } lin_Arr_RtChanWaitNode_64;
lin_T_RtList * lin_list_new_traced(size_t v_elemSizeIn, int64_t v_initCapIn, int v_kind, lin_T_RtTypeDesc * v_elemDesc);
lin_T_RtList * lin_list_new(size_t v_elemSize, int64_t v_initCap);
void lin_list_ensure(lin_T_RtList * v_lPtr, int64_t v_need);
void lin_list_check_bounds(int64_t v_idx, int64_t v_len);
lin_T_RtSlice lin_list_slice(lin_T_RtList * v_lPtr, int64_t v_startIn, int64_t v_endIn);
lin_T_RtSlice lin_slice_sub(lin_T_RtSlice v_s, int64_t v_startIn, int64_t v_endIn, size_t v_elemSize);
uint64_t lin_hash_i64(void * v_key);
bool lin_eq_i64_ptr(void * v_a, void * v_b);
uint64_t lin_hash_str(void * v_key);
bool lin_eq_str_ptr(void * v_a, void * v_b);
static void lin_fn_MapAllocBuckets(lin_T_RtMap * v_mPtr, int64_t v_cap);
lin_T_RtMap * lin_map_new_traced2(size_t v_keySizeIn, size_t v_valSize, lin_CF_CFunc_Fn_RawPtr__CVoid__U64 v_hashFn, lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool v_eqFn, int v_keyKind, lin_T_RtTypeDesc * v_keyDesc, int v_valKind, lin_T_RtTypeDesc * v_valDesc);
lin_T_RtMap * lin_map_new_traced(size_t v_keySizeIn, size_t v_valSize, lin_CF_CFunc_Fn_RawPtr__CVoid__U64 v_hashFn, lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool v_eqFn, int v_keyKind, int v_valKind, lin_T_RtTypeDesc * v_valDesc);
lin_T_RtMap * lin_map_new(size_t v_keySize, size_t v_valSize, lin_CF_CFunc_Fn_RawPtr__CVoid__U64 v_hashFn, lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool v_eqFn);
static void lin_fn_MapRehash(lin_T_RtMap * v_mPtr, int64_t v_newCap);
void lin_map_set(lin_T_RtMap * v_mPtr, void * v_key, void * v_val);
static int64_t lin_fn_MapFind(lin_T_RtMap * v_mPtr, void * v_key);
bool lin_map_get(lin_T_RtMap * v_mPtr, void * v_key, void * v_outVal);
bool lin_map_has(lin_T_RtMap * v_mPtr, void * v_key);
bool lin_map_delete(lin_T_RtMap * v_mPtr, void * v_key);
int64_t lin_map_len(lin_T_RtMap * v_mPtr);
int64_t lin_map_cap(lin_T_RtMap * v_mPtr);
bool lin_map_entry_at(lin_T_RtMap * v_mPtr, int64_t v_idx, void * v_outKey, void * v_outVal);
size_t lin_defer_mark(void);
void lin_defer_push(lin_CF_CFunc_Fn_RawPtr__CVoid__Unit v_fn, lin_CF_CFunc_Fn_RawPtr__CVoid__Unit v_trace, void * v_env, size_t v_envSize);
void lin_defer_run_until(size_t v_mark);
static void lin_fn_DeferMarkGcEntries(void);
size_t lin_rt_defer_used(void);
void lin_rt_defer_restore(size_t v_topOff, size_t v_used);
static void lin_fn_DeferResetThread(void);
static void lin_fn_DeferCleanupThread(void);
static void lin_fn_TraceStringBuilder(void * v_raw);
static void lin_fn_TraceList(void * v_raw);
static void lin_fn_TraceMap(void * v_raw);
static void lin_fn_TraceChannel(void * v_raw);
static void lin_fn_TraceMutex(void * v_raw);
static void lin_fn_TraceTask(void * v_raw);
static void lin_fn_GcMarkElem(uint8_t * v_elem, int v_kind, lin_T_RtTypeDesc * v_desc);
static void lin_fn_GcMarkPtr(void * v_payload);
void lin_gc_mark(void * v_payload);
void lin_gc_mark_str(lin_T_RtString v_s);
void lin_gc_trace_str(void * v_raw);
static void lin_fn_GcCollectLocked(void);
void lin_gc_collect(void);
static void * lin_fn_GcAllocRaw(lin_T_RtTypeDesc * v_desc, size_t v_payloadSize);
void * lin_gc_alloc(lin_T_RtTypeDesc * v_desc);
void lin_gc_shutdown(void);
size_t lin_gc_live_objects(void);
int lin_rt_gc_inhibit_get(void);
void lin_rt_gc_inhibit_set(int v_v);
void * lin_rt_gc_alloc_bytes(size_t v_sz);
_Noreturn void lin_os_exit(int64_t v_code);
_Noreturn void lin_panic(lin_T_RtString v_msg);
static void lin_fn_TestFailCstr(char * v_msg);
void lin_assert(bool v_cond, lin_T_RtString v_msg);
void lin_assert_eq_i64(int64_t v_actual, int64_t v_expected);
void lin_assert_eq_f64(double v_actual, double v_expected);
void lin_assert_eq_bool(bool v_actual, bool v_expected);
void lin_assert_eq_str(lin_T_RtString v_actual, lin_T_RtString v_expected);
void lin_assert_ne_i64(int64_t v_actual, int64_t v_expected);
void lin_assert_ne_f64(double v_actual, double v_expected);
void lin_assert_ne_bool(bool v_actual, bool v_expected);
void lin_assert_ne_str(lin_T_RtString v_actual, lin_T_RtString v_expected);
lin_T_RtString lin_test_temp_dir(lin_T_RtString v_testName);
void lin_bench_keep(void * v_p);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int64_t write(int, void *, size_t);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int64_t read(int, void *, size_t);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int clock_gettime(int, int64_t *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int mkdir(char *, uint32_t);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern void * opendir(char *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern void * readdir(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int closedir(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_mutex_init(void *, void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_mutex_lock(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_mutex_unlock(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_cond_init(void *, void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_cond_wait(void *, void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_cond_signal(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_cond_broadcast(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_once(void *, lin_CF_CFunc_Fn__Unit);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_create(void * *, void *, lin_CF_CFunc_Fn_RawPtr__CVoid__RawPtr__CVoid, void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_join(void *, void * *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
static void lin_fn_UnixInitGcMutex(void);
void lin_plat_gc_lock(void);
void lin_plat_gc_unlock(void);
static void lin_fn_UnixWriteFdRaw(int v_fd, char * v_data, int64_t v_len, bool v_nl);
void lin_plat_write_stdout(char * v_data, int64_t v_len, bool v_nl);
void lin_plat_write_stderr(char * v_data, int64_t v_len, bool v_nl);
void lin_plat_write_panic(char * v_data, int64_t v_len);
void lin_plat_flush_stdout(void);
void lin_os_write_stdout(lin_T_RtString v_s);
static bool lin_fn_PlatReadStdinByte(uint8_t * v_outByte);
lin_T_RtString lin_os_read_stdin_line(void);
static int64_t lin_fn_PlatReadStdinExact(uint8_t * v_buf, int64_t v_n);
lin_T_RtString lin_os_read_stdin_bytes(int64_t v_n);
static void lin_fn_PlatInitConsoleUtf8(void);
void lin_set_args(int v_argc, char * * v_argv);
static void lin_fn_ListPushRtString(lin_T_RtList * v_lPtr, lin_T_RtString v_s);
lin_T_RtList * lin_os_args(void);
lin_T_RtString lin_os_env(lin_T_RtString v_name);
lin_T_RtString lin_os_read_file(lin_T_RtString v_path);
bool lin_os_write_file(lin_T_RtString v_path, lin_T_RtString v_content);
void * lin_fs_open(lin_T_RtString v_path, lin_T_RtString v_mode);
int64_t lin_fs_write(void * v_fp, lin_T_RtString v_content);
lin_T_RtString lin_fs_read_chunk(void * v_fp, int64_t v_cap);
void lin_fs_close(void * v_fp);
bool lin_os_is_dir(lin_T_RtString v_path);
static bool lin_fn_IsDotOrDotDot(char * v_name);
static int lin_fn_PlatCmpRtStr(lin_T_RtString v_a, lin_T_RtString v_b);
static void lin_fn_PlatSortRtStrings(lin_T_RtString * v_arr, int64_t v_count);
static int64_t lin_fn_UnixDirentNameOff(void);
lin_T_RtList * lin_os_list_dir(lin_T_RtString v_dir);
static void lin_fn_PlatMkdirSingle(char * v_path);
bool lin_os_mkdir_all(lin_T_RtString v_dir);
bool lin_os_remove(lin_T_RtString v_path);
int64_t lin_os_now_nanos(void);
int64_t lin_os_run_cmd(lin_T_RtString v_cmd);
lin_T_RtString lin_os_host_os(void);
lin_T_RtString lin_os_host_arch(void);
void lin_bench_run(char * v_name, lin_CF_CFunc_Fn__Unit v_fn);
void lin_bench_iter(lin_T_RtString v_name, int64_t v_bytesPerOp, lin_CF_CFunc_Fn_RawPtr__CVoid__Unit v_fn, void * v_env);
void * lin_plat_mutex_create(void);
void lin_plat_mutex_lock(void * v_m);
void lin_plat_mutex_unlock(void * v_m);
void * lin_plat_chan_create(void);
void lin_plat_chan_lock(void * v_s);
void lin_plat_chan_unlock(void * v_s);
void lin_plat_chan_wait_not_empty(void * v_s);
void lin_plat_chan_wait_not_full(void * v_s);
void lin_plat_chan_signal_not_empty(void * v_s);
void lin_plat_chan_signal_not_full(void * v_s);
void lin_plat_chan_broadcast_all(void * v_s);
void * lin_plat_cond_create(void);
void lin_plat_cond_wait(void * v_c, void * v_lock);
void lin_plat_cond_signal(void * v_c);
static void * lin_fn_UnixThreadEntry(void * v_arg);
void * lin_plat_thread_spawn(void * v_taskPtr);
void lin_plat_thread_join(void * v_handle);
static char * lin_fn_GcAllocRawBytes(int64_t v_sz);
lin_T_RtString lin_str_concat(lin_T_RtString v_a, lin_T_RtString v_b);
uint8_t lin_str_byte_at(lin_T_RtString v_s, int64_t v_idx);
lin_T_RtString lin_str_slice(lin_T_RtString v_s, int64_t v_startIn, int64_t v_endIn);
bool lin_str_contains(lin_T_RtString v_s, lin_T_RtString v_sub);
lin_T_RtString lin_i64_to_str(int64_t v_n);
void * lin_raw_alloc(int64_t v_bytes);
void lin_raw_free(void * v_ptr);
uint8_t * lin_str_as_raw_ptr(lin_T_RtString v_s);
uint8_t * lin_str_to_cstr(lin_T_RtString v_s);
lin_T_RtString lin_str_from_cstr(uint8_t * v_p);
lin_T_RtString lin_str_from_bytes(uint8_t * v_p, int64_t v_len);
lin_T_RtStringBuilder * lin_sb_new(void);
static void lin_fn_SbGrow(lin_T_RtStringBuilder * v_sbPtr, int64_t v_extra);
void lin_sb_append(lin_T_RtStringBuilder * v_sbPtr, lin_T_RtString v_s);
static void lin_fn_SbAppendCstrLen(lin_T_RtStringBuilder * v_sbPtr, char * v_p, int64_t v_len);
void lin_sb_append_i64(lin_T_RtStringBuilder * v_sbPtr, int64_t v_n);
void lin_sb_append_u64(lin_T_RtStringBuilder * v_sbPtr, uint64_t v_n);
void lin_sb_append_f64(lin_T_RtStringBuilder * v_sbPtr, double v_v);
void lin_sb_append_bool(lin_T_RtStringBuilder * v_sbPtr, bool v_b);
void lin_sb_append_char(lin_T_RtStringBuilder * v_sbPtr, uint32_t v_c);
void lin_sb_append_rune(lin_T_RtStringBuilder * v_sbPtr, uint32_t v_cp);
int64_t lin_sb_len(lin_T_RtStringBuilder * v_sbPtr);
lin_T_RtString lin_sb_build(lin_T_RtStringBuilder * v_sbPtr);
void lin_print_i64(int64_t v_v, bool v_nl);
void lin_print_u64(uint64_t v_v, bool v_nl);
void lin_print_f64(double v_v, bool v_nl);
void lin_print_bool(bool v_v, bool v_nl);
void lin_print_char(uint32_t v_v, bool v_nl);
void lin_print_str(lin_T_RtString v_s, bool v_nl);
lin_T_RtMutex * lin_mutex_new_traced(size_t v_valSizeIn, void * v_initVal, int v_valKind, lin_T_RtTypeDesc * v_valDesc);
lin_T_RtMutex * lin_mutex_new(void);
void * lin_mutex_val_ptr(lin_T_RtMutex * v_mPtr);
void lin_mutex_lock(lin_T_RtMutex * v_mPtr);
void lin_mutex_unlock(lin_T_RtMutex * v_mPtr);
lin_T_RtChannel * lin_chan_new_traced(size_t v_elemSizeIn, int64_t v_capIn, int v_elemKind, lin_T_RtTypeDesc * v_elemDesc);
static void lin_fn_NotifyChanWaiters(lin_T_RtChannel * v_chPtr);
bool lin_chan_send_res(lin_T_RtChannel * v_chPtr, void * v_val);
int lin_chan_try_send(lin_T_RtChannel * v_chPtr, void * v_val);
bool lin_chan_recv(lin_T_RtChannel * v_chPtr, void * v_outVal);
int lin_chan_try_recv(lin_T_RtChannel * v_chPtr, void * v_outVal);
void lin_chan_close(lin_T_RtChannel * v_chPtr);
int64_t lin_chan_len(lin_T_RtChannel * v_chPtr);
int64_t lin_chan_cap(lin_T_RtChannel * v_chPtr);
bool lin_chan_is_closed(lin_T_RtChannel * v_chPtr);
static lin_T_RtSelectSignal * lin_fn_EnsureSelectSignal(void);
static void lin_fn_SelectUnlockAll(lin_T_RtChannel * * v_uniqChans, int64_t v_uniqCount);
static int64_t lin_fn_SelectRunWithBufs(lin_T_RtSelectCase * v_casesPtr, int64_t v_count, bool v_hasDefault, bool * v_outOk, lin_T_RtChannel * * v_uniqChans, lin_T_RtChanWaitNode * v_waitNodes);
int64_t lin_chan_select(lin_T_RtSelectCase * v_casesPtr, int64_t v_count, bool v_hasDefault, bool * v_outOk);
static void lin_fn_LinTaskRecoverTramp(void * v_rawTask);
void lin_rt_task_run_and_cleanup(void * v_rawTask);
lin_T_RtTask * lin_task_spawn_traced(lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Unit v_fn, void * v_env, size_t v_resSizeIn, int v_resKind, lin_T_RtTypeDesc * v_resDesc);
void lin_task_join_val(lin_T_RtTask * v_tPtr, void * v_outRes);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern void * lin_plat_try_recover_unwind(char *, int64_t, lin_T_RtGcRootFrame * *, size_t *, size_t *, int *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern _Noreturn void lin_plat_recover_longjmp(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern bool lin_recover_run(lin_CF_CFunc_Fn_RawPtr__CVoid__Unit, void *, lin_T_RtString *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern bool lin_plat_test_active(void);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern _Noreturn void lin_test_fail(lin_T_RtString);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
static lin_T_RtString lin_fn_RtStrLit(char * v_p, int64_t v_len);
static lin_T_RtString lin_fn_RtStrHeap(char * v_p, int64_t v_len);
static bool lin_fn_RtStrEq(lin_T_RtString v_a, lin_T_RtString v_b);
static const int lin_c_ELEM_RAW = ((int)0);
static const int lin_c_ELEM_PTR = ((int)1);
static const int lin_c_ELEM_STR = ((int)2);
static const int lin_c_ELEM_STRUCT = ((int)3);
static _Thread_local lin_Arr_U8_4096 lin_g_gDeferInline = ((lin_Arr_U8_4096){0});
static _Thread_local uint8_t * lin_g_gDeferBuf = ((uint8_t *)NULL);
static _Thread_local size_t lin_g_gDeferCap = ((uint64_t)0ULL);
static _Thread_local size_t lin_g_gDeferUsed = ((uint64_t)0ULL);
static _Thread_local size_t lin_g_gDeferTopOff = ((uint64_t)0ULL);
_Thread_local lin_T_RtGcRootFrame * lin_gc_top_frame = ((lin_T_RtGcRootFrame *)NULL);
static _Thread_local int lin_g_gGcInhibit = ((int)0);
static lin_T_RtGcHeader * lin_g_gGcHead = ((lin_T_RtGcHeader *)NULL);
static size_t lin_g_gGcLiveBytes = ((uint64_t)0ULL);
static size_t lin_g_gGcLiveCount = ((uint64_t)0ULL);
static size_t lin_g_gGcThreshold = (((int64_t)512) * ((int64_t)1024));
static int lin_g_gActiveThreads = ((int)0);
static lin_T_RtTypeDesc lin_g_gRawBytesDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"Bytes"), .f_size = ((size_t)(((int64_t)0))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)NULL) });
static lin_T_RtTypeDesc lin_g_gSbDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"StringBuilder"), .f_size = ((size_t)(((int64_t)sizeof(lin_T_RtStringBuilder)))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_TraceStringBuilder) });
static lin_T_RtTypeDesc lin_g_gListDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"List"), .f_size = ((size_t)(((int64_t)sizeof(lin_T_RtList)))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_TraceList) });
static lin_T_RtTypeDesc lin_g_gMapDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"Map"), .f_size = ((size_t)(((int64_t)sizeof(lin_T_RtMap)))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_TraceMap) });
static lin_T_RtTypeDesc lin_g_gChanDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"Channel"), .f_size = ((size_t)(((int64_t)sizeof(lin_T_RtChannel)))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_TraceChannel) });
static lin_T_RtTypeDesc lin_g_gMutexDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"Mutex"), .f_size = ((size_t)(((int64_t)sizeof(lin_T_RtMutex)))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_TraceMutex) });
static lin_T_RtTypeDesc lin_g_gTaskDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"Task"), .f_size = ((size_t)(((int64_t)sizeof(lin_T_RtTask)))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_TraceTask) });
static int64_t lin_g_gTestTmpSeq = ((int64_t)0);
static void * lin_g_gBenchSink = ((void *)NULL);
static int lin_g_gArgc = ((int)(((int64_t)0)));
static char * * lin_g_gArgv = ((char * *)NULL);
static lin_Arr_U64_4 lin_g_gUnixGcOnce = ((lin_Arr_U64_4){0});
static lin_Arr_U64_8 lin_g_gUnixGcMutex = ((lin_Arr_U64_8){0});
static _Thread_local lin_T_RtSelectSignal lin_g_gSelectSignal = ((lin_T_RtSelectSignal){ .f_lock = ((void *)NULL), .f_cond = ((void *)NULL), .f_notified = false, .f_inited = false });
static _Thread_local uint64_t lin_g_gSelectRng = ((uint64_t)0x9E3779B97F4A7C15ULL);


static void lin_fn_TraceStringBuilder(void * v_raw) {
    {
        lin_T_RtStringBuilder v_sb = (*(((lin_T_RtStringBuilder *)(v_raw))));
        lin_fn_GcMarkPtr(((void *)((v_sb).f_data)));
    }
}

static void lin_fn_TraceList(void * v_raw) {
    {
        lin_T_RtList v_l = (*(((lin_T_RtList *)(v_raw))));
        lin_fn_GcMarkPtr((v_l).f_data);
        if (((!((((v_l).f_data) == NULL))) && ((v_l).f_elemKind != lin_c_ELEM_RAW))) {
            uint8_t * v_arr = ((uint8_t *)((v_l).f_data));
            int64_t v_esz = ((int64_t)((v_l).f_elemSize));
            int64_t v_i = ((int64_t)0);
            while ((v_i < (v_l).f_len)) {
                lin_fn_GcMarkElem(((v_arr) + ((v_esz * v_i))), (v_l).f_elemKind, (v_l).f_elemDesc);
                v_i += ((int64_t)1);
            }
        }
    }
}

static void lin_fn_TraceMap(void * v_raw) {
    {
        lin_T_RtMap v_m = (*(((lin_T_RtMap *)(v_raw))));
        lin_fn_GcMarkPtr(((void *)((v_m).f_states)));
        lin_fn_GcMarkPtr(((void *)((v_m).f_keys)));
        lin_fn_GcMarkPtr(((void *)((v_m).f_vals)));
        if (((!((((v_m).f_states) == NULL))) && (((v_m).f_keyKind != lin_c_ELEM_RAW) || ((v_m).f_valKind != lin_c_ELEM_RAW)))) {
            int64_t v_ksz = ((int64_t)((v_m).f_keySize));
            int64_t v_vsz = ((int64_t)((v_m).f_valSize));
            int64_t v_i = ((int64_t)0);
            while ((v_i < (v_m).f_cap)) {
                if (((((v_m).f_states)[v_i]) == ((uint8_t)(((int64_t)1))))) {
                    if (((!((((v_m).f_keys) == NULL))) && ((v_m).f_keyKind != lin_c_ELEM_RAW))) {
                        lin_fn_GcMarkElem((((v_m).f_keys) + ((v_ksz * v_i))), (v_m).f_keyKind, (v_m).f_keyDesc);
                    }
                    if (((!((((v_m).f_vals) == NULL))) && ((v_m).f_valKind != lin_c_ELEM_RAW))) {
                        lin_fn_GcMarkElem((((v_m).f_vals) + ((v_vsz * v_i))), (v_m).f_valKind, (v_m).f_valDesc);
                    }
                }
                v_i += ((int64_t)1);
            }
        }
    }
}

static void lin_fn_TraceChannel(void * v_raw) {
    {
        lin_T_RtChannel v_ch = (*(((lin_T_RtChannel *)(v_raw))));
        lin_fn_GcMarkPtr(((void *)((v_ch).f_buf)));
        if (((!((((v_ch).f_buf) == NULL))) && ((v_ch).f_elemKind != lin_c_ELEM_RAW))) {
            int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
            int64_t v_i = ((int64_t)0);
            while ((v_i < (v_ch).f_count)) {
                int64_t v_idx = ((((v_ch).f_head + v_i)) % ((v_ch).f_cap));
                lin_fn_GcMarkElem((((v_ch).f_buf) + ((v_esz * v_idx))), (v_ch).f_elemKind, (v_ch).f_elemDesc);
                v_i += ((int64_t)1);
            }
        }
    }
}

static void lin_fn_TraceMutex(void * v_raw) {
    {
        lin_T_RtMutex v_m = (*(((lin_T_RtMutex *)(v_raw))));
        lin_fn_GcMarkPtr((v_m).f_val);
        if (((!((((v_m).f_val) == NULL))) && ((v_m).f_valKind != lin_c_ELEM_RAW))) {
            lin_fn_GcMarkElem(((uint8_t *)((v_m).f_val)), (v_m).f_valKind, (v_m).f_valDesc);
        }
    }
}

static void lin_fn_TraceTask(void * v_raw) {
    {
        lin_T_RtTask v_t = (*(((lin_T_RtTask *)(v_raw))));
        lin_fn_GcMarkPtr((v_t).f_env);
        lin_fn_GcMarkPtr((v_t).f_res);
        if (((!((((v_t).f_res) == NULL))) && ((v_t).f_resKind != lin_c_ELEM_RAW))) {
            lin_fn_GcMarkElem(((uint8_t *)((v_t).f_res)), (v_t).f_resKind, (v_t).f_resDesc);
        }
        if ((v_t).f_panicked) {
            lin_gc_mark_str((v_t).f_panicMsg);
        }
    }
}

lin_T_RtList * lin_list_new_traced(size_t v_elemSizeIn, int64_t v_initCapIn, int v_kind, lin_T_RtTypeDesc * v_elemDesc) {
    lin_T_RtList * _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtList * v_lPtr = ((lin_T_RtList *)(lin_fn_GcAllocRaw((&(lin_g_gListDesc)), ((size_t)(((int64_t)sizeof(lin_T_RtList)))))));
        size_t _lin_b2 = {0};
        if ((((int64_t)(v_elemSizeIn)) > ((int64_t)0))) {
            _lin_b2 = v_elemSizeIn;
        } else {
            _lin_b2 = ((size_t)(((int64_t)1)));
        }
        size_t v_esz = _lin_b2;
        int64_t _lin_b3 = {0};
        if ((v_initCapIn > ((int64_t)0))) {
            _lin_b3 = v_initCapIn;
        } else {
            _lin_b3 = ((int64_t)4);
        }
        int64_t v_cap = _lin_b3;
        void * v_data = lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)((((int64_t)(v_esz)) * v_cap))));
        (*(v_lPtr)) = ((lin_T_RtList){ .f_data = v_data, .f_len = ((int64_t)0), .f_cap = v_cap, .f_elemSize = v_esz, .f_elemKind = v_kind, .f_elemDesc = v_elemDesc });
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = v_lPtr;
    }
    lin_T_RtList * _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtList * lin_list_new(size_t v_elemSize, int64_t v_initCap) {
    lin_T_RtList * _lin_ret = lin_list_new_traced(v_elemSize, v_initCap, lin_c_ELEM_RAW, ((lin_T_RtTypeDesc *)NULL));
    return _lin_ret;
}

void lin_list_ensure(lin_T_RtList * v_lPtr, int64_t v_need) {
    {
        lin_T_RtList v_l = (*(v_lPtr));
        if ((v_need <= (v_l).f_cap)) {
            return;
        }
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        int64_t _lin_b1 = {0};
        if (((v_l).f_cap > ((int64_t)0))) {
            _lin_b1 = ((v_l).f_cap * ((int64_t)2));
        } else {
            _lin_b1 = ((int64_t)4);
        }
        int64_t v_ncap = _lin_b1;
        while ((v_ncap < v_need)) {
            v_ncap *= ((int64_t)2);
        }
        int64_t v_esz = ((int64_t)((v_l).f_elemSize));
        void * v_ndata = lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)((v_esz * v_ncap))));
        if ((((v_l).f_len > ((int64_t)0)) && (!((((v_l).f_data) == NULL))))) {
            memcpy(v_ndata, (v_l).f_data, ((size_t)((v_esz * (v_l).f_len))));
        }
        (v_l).f_data = v_ndata;
        (v_l).f_cap = v_ncap;
        (*(v_lPtr)) = v_l;
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
    }
}

void lin_list_check_bounds(int64_t v_idx, int64_t v_len) {
    if (((v_idx < ((int64_t)0)) || (v_idx >= v_len))) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            int64_t v_n = ((int64_t)(snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"index %lld out of bounds (len %lld)"), ((long long)(v_idx)), ((long long)(v_len)))));
            lin_panic(lin_fn_RtStrLit(v_p, v_n));
        }
    }
}

lin_T_RtSlice lin_list_slice(lin_T_RtList * v_lPtr, int64_t v_startIn, int64_t v_endIn) {
    lin_T_RtSlice _lin_b1 = {0};
    {
        lin_T_RtList v_l = (*(v_lPtr));
        int64_t v_start = v_startIn;
        int64_t v_end = v_endIn;
        if ((v_start < ((int64_t)0))) {
            v_start = ((int64_t)0);
        }
        if ((v_end > (v_l).f_len)) {
            v_end = (v_l).f_len;
        }
        if ((v_start > v_end)) {
            v_start = v_end;
        }
        int64_t v_esz = ((int64_t)((v_l).f_elemSize));
        void * v_ptr = ((void *)(((((uint8_t *)((v_l).f_data))) + ((v_esz * v_start)))));
        _lin_b1 = ((lin_T_RtSlice){ .f_data = v_ptr, .f_len = (v_end - v_start) });
    }
    lin_T_RtSlice _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtSlice lin_slice_sub(lin_T_RtSlice v_s, int64_t v_startIn, int64_t v_endIn, size_t v_elemSize) {
    int64_t v_start = v_startIn;
    int64_t v_end = v_endIn;
    if ((v_start < ((int64_t)0))) {
        v_start = ((int64_t)0);
    }
    if ((v_end > (v_s).f_len)) {
        v_end = (v_s).f_len;
    }
    if ((v_start > v_end)) {
        v_start = v_end;
    }
    lin_T_RtSlice _lin_b1 = {0};
    {
        void * v_ptr = ((void *)(((((uint8_t *)((v_s).f_data))) + ((((int64_t)(v_elemSize)) * v_start)))));
        _lin_b1 = ((lin_T_RtSlice){ .f_data = v_ptr, .f_len = (v_end - v_start) });
    }
    lin_T_RtSlice _lin_ret = _lin_b1;
    return _lin_ret;
}

uint64_t lin_hash_i64(void * v_key) {
    uint64_t _lin_b1 = {0};
    {
        uint64_t v_x = ((uint64_t)0ULL);
        memcpy(((void *)((&(v_x)))), v_key, ((size_t)(((int64_t)sizeof(int64_t)))));
        v_x = (v_x ^ (v_x >> ((int64_t)33)));
        v_x = (v_x * ((uint64_t)0xff51afd7ed558ccdULL));
        v_x = (v_x ^ (v_x >> ((int64_t)33)));
        _lin_b1 = v_x;
    }
    uint64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_eq_i64_ptr(void * v_a, void * v_b) {
    bool _lin_b1 = {0};
    {
        int64_t v_x = ((int64_t)0);
        int64_t v_y = ((int64_t)0);
        memcpy(((void *)((&(v_x)))), v_a, ((size_t)(((int64_t)sizeof(int64_t)))));
        memcpy(((void *)((&(v_y)))), v_b, ((size_t)(((int64_t)sizeof(int64_t)))));
        _lin_b1 = (v_x == v_y);
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

uint64_t lin_hash_str(void * v_key) {
    uint64_t _lin_b1 = {0};
    {
        lin_T_RtString * v_s = ((lin_T_RtString *)(v_key));
        uint64_t v_h = ((uint64_t)14695981039346656037ULL);
        uint8_t * v_p = ((uint8_t *)((v_s)->f_data));
        int64_t v_n = (v_s)->f_len;
        int64_t v_i = ((int64_t)0);
        while ((v_i < v_n)) {
            v_h = (v_h ^ ((uint64_t)(((v_p)[v_i]))));
            v_h = (v_h * ((uint64_t)1099511628211ULL));
            v_i += ((int64_t)1);
        }
        _lin_b1 = v_h;
    }
    uint64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_eq_str_ptr(void * v_a, void * v_b) {
    bool _lin_b1 = {0};
    {
        lin_T_RtString * v_x = ((lin_T_RtString *)(v_a));
        lin_T_RtString * v_y = ((lin_T_RtString *)(v_b));
        if (((v_x)->f_len != (v_y)->f_len)) {
            bool _lin_ret = false;
            return _lin_ret;
        }
        if ((((v_x)->f_len == ((int64_t)0)) || (((int64_t)(uintptr_t)((v_x)->f_data)) == ((int64_t)(uintptr_t)((v_y)->f_data))))) {
            bool _lin_ret = true;
            return _lin_ret;
        }
        uint8_t * v_px = ((uint8_t *)((v_x)->f_data));
        uint8_t * v_py = ((uint8_t *)((v_y)->f_data));
        int64_t v_i = ((int64_t)0);
        while ((v_i < (v_x)->f_len)) {
            if ((((v_px)[v_i]) != ((v_py)[v_i]))) {
                bool _lin_ret = false;
                return _lin_ret;
            }
            v_i += ((int64_t)1);
        }
        _lin_b1 = true;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtMap * lin_map_new_traced2(size_t v_keySizeIn, size_t v_valSize, lin_CF_CFunc_Fn_RawPtr__CVoid__U64 v_hashFn, lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool v_eqFn, int v_keyKind, lin_T_RtTypeDesc * v_keyDesc, int v_valKind, lin_T_RtTypeDesc * v_valDesc) {
    lin_T_RtMap * _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtMap * v_mPtr = ((lin_T_RtMap *)(lin_fn_GcAllocRaw((&(lin_g_gMapDesc)), ((size_t)(((int64_t)sizeof(lin_T_RtMap)))))));
        size_t _lin_b2 = {0};
        if ((((int64_t)(v_keySizeIn)) > ((int64_t)0))) {
            _lin_b2 = v_keySizeIn;
        } else {
            _lin_b2 = ((size_t)(((int64_t)1)));
        }
        size_t v_ksz = _lin_b2;
        (*(v_mPtr)) = ((lin_T_RtMap){ .f_states = ((uint8_t *)NULL), .f_keys = ((uint8_t *)NULL), .f_vals = ((uint8_t *)NULL), .f_len = ((int64_t)0), .f_cap = ((int64_t)0), .f_keySize = v_ksz, .f_valSize = v_valSize, .f_hash = v_hashFn, .f_eq = v_eqFn, .f_keyKind = v_keyKind, .f_keyDesc = v_keyDesc, .f_valKind = v_valKind, .f_valDesc = v_valDesc });
        lin_fn_MapAllocBuckets(v_mPtr, ((int64_t)16));
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = v_mPtr;
    }
    lin_T_RtMap * _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtMap * lin_map_new_traced(size_t v_keySizeIn, size_t v_valSize, lin_CF_CFunc_Fn_RawPtr__CVoid__U64 v_hashFn, lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool v_eqFn, int v_keyKind, int v_valKind, lin_T_RtTypeDesc * v_valDesc) {
    lin_T_RtMap * _lin_ret = lin_map_new_traced2(v_keySizeIn, v_valSize, v_hashFn, v_eqFn, v_keyKind, ((lin_T_RtTypeDesc *)NULL), v_valKind, v_valDesc);
    return _lin_ret;
}

lin_T_RtMap * lin_map_new(size_t v_keySize, size_t v_valSize, lin_CF_CFunc_Fn_RawPtr__CVoid__U64 v_hashFn, lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool v_eqFn) {
    lin_T_RtMap * _lin_ret = lin_map_new_traced(v_keySize, v_valSize, v_hashFn, v_eqFn, lin_c_ELEM_RAW, lin_c_ELEM_RAW, ((lin_T_RtTypeDesc *)NULL));
    return _lin_ret;
}

void lin_map_set(lin_T_RtMap * v_mPtr, void * v_key, void * v_val) {
    {
        lin_T_RtMap v_m = (*(v_mPtr));
        if (((((v_m).f_len + ((int64_t)1)) * ((int64_t)10)) >= ((v_m).f_cap * ((int64_t)7)))) {
            lin_fn_MapRehash(v_mPtr, ((v_m).f_cap * ((int64_t)2)));
            v_m = (*(v_mPtr));
        }
        uint64_t v_mask = ((uint64_t)(((v_m).f_cap - ((int64_t)1))));
        uint64_t v_idx = (((v_m).f_hash)(v_key) & v_mask);
        int64_t v_ksz = ((int64_t)((v_m).f_keySize));
        int64_t v_vsz = ((int64_t)((v_m).f_valSize));
        int64_t v_firstTomb = (-((int64_t)1));
        int64_t v_step = ((int64_t)0);
        while ((v_step < (v_m).f_cap)) {
            int64_t v_slot = ((int64_t)(((v_idx + ((uint64_t)(v_step))) & v_mask)));
            uint8_t v_st = (((v_m).f_states)[v_slot]);
            if ((v_st == ((uint8_t)(((int64_t)0))))) {
                int64_t _lin_b1 = {0};
                if ((v_firstTomb >= ((int64_t)0))) {
                    _lin_b1 = v_firstTomb;
                } else {
                    _lin_b1 = v_slot;
                }
                int64_t v_dst = _lin_b1;
                (((v_m).f_states)[v_dst]) = ((uint8_t)(((int64_t)1)));
                memcpy(((void *)((((v_m).f_keys) + ((v_ksz * v_dst))))), v_key, (v_m).f_keySize);
                if (((v_vsz == ((int64_t)8)) && (!(((v_val) == NULL))))) {
                    (*(((int64_t *)((((v_m).f_vals) + ((((int64_t)8) * v_dst))))))) = (*(((int64_t *)(v_val))));
                } else {
                    if (((v_vsz > ((int64_t)0)) && (!(((v_val) == NULL))))) {
                        memcpy(((void *)((((v_m).f_vals) + ((v_vsz * v_dst))))), v_val, (v_m).f_valSize);
                    }
                }
                (v_m).f_len += ((int64_t)1);
                (*(v_mPtr)) = v_m;
                return;
            }
            if ((v_st == ((uint8_t)(((int64_t)2))))) {
                if ((v_firstTomb < ((int64_t)0))) {
                    v_firstTomb = v_slot;
                }
                v_step += ((int64_t)1);
                continue;
            }
            if (((v_m).f_eq)(((void *)((((v_m).f_keys) + ((v_ksz * v_slot))))), v_key)) {
                if (((v_vsz == ((int64_t)8)) && (!(((v_val) == NULL))))) {
                    (*(((int64_t *)((((v_m).f_vals) + ((((int64_t)8) * v_slot))))))) = (*(((int64_t *)(v_val))));
                } else {
                    if (((v_vsz > ((int64_t)0)) && (!(((v_val) == NULL))))) {
                        memcpy(((void *)((((v_m).f_vals) + ((v_vsz * v_slot))))), v_val, (v_m).f_valSize);
                    }
                }
                return;
            }
            v_step += ((int64_t)1);
        }
        if ((v_firstTomb >= ((int64_t)0))) {
            (((v_m).f_states)[v_firstTomb]) = ((uint8_t)(((int64_t)1)));
            memcpy(((void *)((((v_m).f_keys) + ((v_ksz * v_firstTomb))))), v_key, (v_m).f_keySize);
            if (((v_vsz > ((int64_t)0)) && (!(((v_val) == NULL))))) {
                memcpy(((void *)((((v_m).f_vals) + ((v_vsz * v_firstTomb))))), v_val, (v_m).f_valSize);
            }
            (v_m).f_len += ((int64_t)1);
            (*(v_mPtr)) = v_m;
            lin_fn_MapRehash(v_mPtr, (v_m).f_cap);
        }
    }
}

bool lin_map_get(lin_T_RtMap * v_mPtr, void * v_key, void * v_outVal) {
    int64_t v_slot = lin_fn_MapFind(v_mPtr, v_key);
    if ((v_slot < ((int64_t)0))) {
        bool _lin_ret = false;
        return _lin_ret;
    }
    bool _lin_b1 = {0};
    {
        lin_T_RtMap v_m = (*(v_mPtr));
        int64_t v_vsz = ((int64_t)((v_m).f_valSize));
        if (((v_vsz == ((int64_t)8)) && (!(((v_outVal) == NULL))))) {
            (*(((int64_t *)(v_outVal)))) = (*(((int64_t *)((((v_m).f_vals) + ((((int64_t)8) * v_slot)))))));
        } else {
            if (((v_vsz > ((int64_t)0)) && (!(((v_outVal) == NULL))))) {
                memcpy(v_outVal, ((void *)((((v_m).f_vals) + ((v_vsz * v_slot))))), (v_m).f_valSize);
            }
        }
        _lin_b1 = true;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_map_has(lin_T_RtMap * v_mPtr, void * v_key) {
    bool _lin_ret = (lin_fn_MapFind(v_mPtr, v_key) >= ((int64_t)0));
    return _lin_ret;
}

bool lin_map_delete(lin_T_RtMap * v_mPtr, void * v_key) {
    int64_t v_slot = lin_fn_MapFind(v_mPtr, v_key);
    if ((v_slot < ((int64_t)0))) {
        bool _lin_ret = false;
        return _lin_ret;
    }
    bool _lin_b1 = {0};
    {
        lin_T_RtMap v_m = (*(v_mPtr));
        (((v_m).f_states)[v_slot]) = ((uint8_t)(((int64_t)2)));
        (v_m).f_len -= ((int64_t)1);
        (*(v_mPtr)) = v_m;
        _lin_b1 = true;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

int64_t lin_map_len(lin_T_RtMap * v_mPtr) {
    int64_t _lin_ret = (v_mPtr)->f_len;
    return _lin_ret;
}

int64_t lin_map_cap(lin_T_RtMap * v_mPtr) {
    int64_t _lin_ret = (v_mPtr)->f_cap;
    return _lin_ret;
}

bool lin_map_entry_at(lin_T_RtMap * v_mPtr, int64_t v_idx, void * v_outKey, void * v_outVal) {
    bool _lin_b1 = {0};
    {
        lin_T_RtMap v_m = (*(v_mPtr));
        if (((v_idx < ((int64_t)0)) || (v_idx >= (v_m).f_cap))) {
            bool _lin_ret = false;
            return _lin_ret;
        }
        if (((((v_m).f_states)[v_idx]) != ((uint8_t)(((int64_t)1))))) {
            bool _lin_ret = false;
            return _lin_ret;
        }
        int64_t v_ksz = ((int64_t)((v_m).f_keySize));
        int64_t v_vsz = ((int64_t)((v_m).f_valSize));
        if (((v_ksz > ((int64_t)0)) && (!(((v_outKey) == NULL))))) {
            memcpy(v_outKey, ((void *)((((v_m).f_keys) + ((v_ksz * v_idx))))), (v_m).f_keySize);
        }
        if (((v_vsz > ((int64_t)0)) && (!(((v_outVal) == NULL))))) {
            memcpy(v_outVal, ((void *)((((v_m).f_vals) + ((v_vsz * v_idx))))), (v_m).f_valSize);
        }
        _lin_b1 = true;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

size_t lin_defer_mark(void) {
    size_t _lin_ret = lin_g_gDeferTopOff;
    return _lin_ret;
}

void lin_defer_push(lin_CF_CFunc_Fn_RawPtr__CVoid__Unit v_fn, lin_CF_CFunc_Fn_RawPtr__CVoid__Unit v_trace, void * v_env, size_t v_envSize) {
    {
        if (((lin_g_gDeferBuf) == NULL)) {
            lin_g_gDeferBuf = ((uint8_t *)((lin_g_gDeferInline).data));
            lin_g_gDeferCap = ((size_t)(((int64_t)4096)));
            lin_g_gDeferUsed = ((size_t)(((int64_t)16)));
            lin_g_gDeferTopOff = ((size_t)(((int64_t)0)));
        } else {
            if ((((int64_t)(lin_g_gDeferUsed)) < ((int64_t)16))) {
                lin_g_gDeferUsed = ((size_t)(((int64_t)16)));
            }
        }
        int64_t v_esz = ((int64_t)(v_envSize));
        int64_t v_alignedEnv = ((((v_esz + ((int64_t)15))) / (((int64_t)16))) * ((int64_t)16));
        int64_t v_entrySize = ((int64_t)sizeof(lin_T_RtDeferEntry));
        int64_t v_stride = (v_entrySize + v_alignedEnv);
        int64_t v_usedI = ((int64_t)(lin_g_gDeferUsed));
        int64_t v_capI = ((int64_t)(lin_g_gDeferCap));
        if (((v_usedI + v_stride) > v_capI)) {
            int64_t v_ncap = (v_capI * ((int64_t)2));
            while ((v_ncap < (v_usedI + v_stride))) {
                v_ncap *= ((int64_t)2);
            }
            uint8_t * v_inlinePtr = ((uint8_t *)((lin_g_gDeferInline).data));
            if ((((int64_t)(uintptr_t)(lin_g_gDeferBuf)) == ((int64_t)(uintptr_t)(v_inlinePtr)))) {
                uint8_t * v_nbuf = ((uint8_t *)(calloc(((size_t)(((int64_t)1))), ((size_t)(v_ncap)))));
                if (((v_nbuf) == NULL)) {
                    char * v_errMsg = ((char *)"lin runtime: out of defer stack memory\n");
                    lin_plat_write_stderr(v_errMsg, ((int64_t)(strlen(v_errMsg))), false);
                    abort();
                }
                memcpy(((void *)(v_nbuf)), ((void *)(v_inlinePtr)), lin_g_gDeferUsed);
                lin_g_gDeferBuf = v_nbuf;
            } else {
                uint8_t * v_nbuf = ((uint8_t *)(realloc(((void *)(lin_g_gDeferBuf)), ((size_t)(v_ncap)))));
                if (((v_nbuf) == NULL)) {
                    char * v_errMsg = ((char *)"lin runtime: out of defer stack memory\n");
                    lin_plat_write_stderr(v_errMsg, ((int64_t)(strlen(v_errMsg))), false);
                    abort();
                }
                lin_g_gDeferBuf = v_nbuf;
            }
            lin_g_gDeferCap = ((size_t)(v_ncap));
        }
        size_t v_off = lin_g_gDeferUsed;
        lin_T_RtDeferEntry * v_entryPtr = ((lin_T_RtDeferEntry *)(((lin_g_gDeferBuf) + (((int64_t)(v_off))))));
        (*(v_entryPtr)) = ((lin_T_RtDeferEntry){ .f_fn = v_fn, .f_trace = v_trace, .f_prevTopOff = lin_g_gDeferTopOff, .f_prevUsed = v_off, .f_envSize = v_envSize, .f_pad = ((size_t)(((int64_t)0))) });
        if (((!(((v_env) == NULL))) && (v_esz > ((int64_t)0)))) {
            void * v_dstEnv = ((void *)(((v_entryPtr) + (((int64_t)1)))));
            memcpy(v_dstEnv, v_env, v_envSize);
        }
        lin_g_gDeferTopOff = v_off;
        lin_g_gDeferUsed = ((size_t)((v_usedI + v_stride)));
    }
}

void lin_defer_run_until(size_t v_mark) {
    {
        while (((((int64_t)(lin_g_gDeferTopOff)) != ((int64_t)(v_mark))) && (((int64_t)(lin_g_gDeferTopOff)) != ((int64_t)0)))) {
            size_t v_off = lin_g_gDeferTopOff;
            lin_T_RtDeferEntry v_cur = (*(((lin_T_RtDeferEntry *)(((lin_g_gDeferBuf) + (((int64_t)(v_off))))))));
            void * _lin_b1 = {0};
            if ((((int64_t)((v_cur).f_envSize)) > ((int64_t)0))) {
                _lin_b1 = ((void *)(((((lin_g_gDeferBuf) + (((int64_t)(v_off))))) + (((int64_t)sizeof(lin_T_RtDeferEntry))))));
            } else {
                _lin_b1 = ((void *)NULL);
            }
            void * v_envPtr = _lin_b1;
            lin_g_gDeferTopOff = (v_cur).f_prevTopOff;
            if ((!((((v_cur).f_fn) == NULL)))) {
                ((v_cur).f_fn)(v_envPtr);
            }
            if ((((int64_t)(lin_g_gDeferTopOff)) == ((int64_t)((v_cur).f_prevTopOff)))) {
                lin_g_gDeferUsed = (v_cur).f_prevUsed;
            }
        }
    }
}

size_t lin_rt_defer_used(void) {
    size_t _lin_ret = lin_g_gDeferUsed;
    return _lin_ret;
}

void lin_rt_defer_restore(size_t v_topOff, size_t v_used) {
    {
        lin_g_gDeferTopOff = v_topOff;
        if ((!(((lin_g_gDeferBuf) == NULL)))) {
            size_t _lin_b1 = {0};
            if ((((int64_t)(v_used)) >= ((int64_t)16))) {
                _lin_b1 = v_used;
            } else {
                _lin_b1 = ((size_t)(((int64_t)16)));
            }
            lin_g_gDeferUsed = _lin_b1;
        }
    }
}

void lin_gc_mark(void * v_payload) {
    lin_fn_GcMarkPtr(v_payload);
}

void lin_gc_mark_str(lin_T_RtString v_s) {
    {
        if ((((v_s).f_heap != ((uint8_t)(((int64_t)0)))) && (!((((v_s).f_data) == NULL))))) {
            lin_fn_GcMarkPtr(((void *)((v_s).f_data)));
        }
    }
}

void lin_gc_trace_str(void * v_raw) {
    {
        lin_gc_mark_str((*(((lin_T_RtString *)(v_raw)))));
    }
}

void lin_gc_collect(void) {
    {
        lin_plat_gc_lock();
        if ((((int64_t)(lin_g_gActiveThreads)) == ((int64_t)0))) {
            lin_fn_GcCollectLocked();
        }
        lin_plat_gc_unlock();
    }
}

void * lin_gc_alloc(lin_T_RtTypeDesc * v_desc) {
    void * _lin_b1 = {0};
    {
        int64_t _lin_b2 = {0};
        if ((!(((v_desc) == NULL)))) {
            _lin_b2 = ((int64_t)((v_desc)->f_size));
        } else {
            _lin_b2 = ((int64_t)0);
        }
        int64_t v_sz = _lin_b2;
        if ((v_sz == ((int64_t)0))) {
            v_sz = ((int64_t)1);
        }
        _lin_b1 = lin_fn_GcAllocRaw(v_desc, ((size_t)(v_sz)));
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_gc_shutdown(void) {
    {
        lin_T_RtGcHeader * v_cur = lin_g_gGcHead;
        while ((!(((v_cur) == NULL)))) {
            lin_T_RtGcHeader * v_next = (v_cur)->f_next;
            free(((void *)(v_cur)));
            v_cur = v_next;
        }
        lin_g_gGcHead = ((lin_T_RtGcHeader *)NULL);
        lin_g_gGcLiveBytes = ((size_t)(((int64_t)0)));
        lin_g_gGcLiveCount = ((size_t)(((int64_t)0)));
        lin_fn_DeferCleanupThread();
    }
}

size_t lin_gc_live_objects(void) {
    size_t _lin_ret = lin_g_gGcLiveCount;
    return _lin_ret;
}

int lin_rt_gc_inhibit_get(void) {
    int _lin_ret = lin_g_gGcInhibit;
    return _lin_ret;
}

void lin_rt_gc_inhibit_set(int v_v) {
    {
        lin_g_gGcInhibit = v_v;
    }
}

void * lin_rt_gc_alloc_bytes(size_t v_sz) {
    void * _lin_ret = lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), v_sz);
    return _lin_ret;
}

_Noreturn void lin_os_exit(int64_t v_code) {
    lin_gc_shutdown();
    exit(((int)(v_code)));
}

_Noreturn void lin_panic(lin_T_RtString v_msg) {
    {
        lin_T_RtGcRootFrame * v_savedTop = ((lin_T_RtGcRootFrame *)NULL);
        size_t v_savedDeferTop = ((size_t)(((int64_t)0)));
        size_t v_savedDeferUsed = ((size_t)(((int64_t)0)));
        int v_savedInhibit = ((int)(((int64_t)0)));
        void * v_rf = lin_plat_try_recover_unwind((v_msg).f_data, (v_msg).f_len, (&(v_savedTop)), (&(v_savedDeferTop)), (&(v_savedDeferUsed)), (&(v_savedInhibit)));
        if ((!(((v_rf) == NULL)))) {
            lin_defer_run_until(v_savedDeferTop);
            lin_rt_defer_restore(v_savedDeferTop, v_savedDeferUsed);
            lin_gc_top_frame = v_savedTop;
            lin_g_gGcInhibit = v_savedInhibit;
            lin_plat_recover_longjmp(v_rf);
        }
        if (lin_plat_test_active()) {
            lin_test_fail(v_msg);
        }
        lin_defer_run_until(((size_t)(((int64_t)0))));
        lin_plat_write_panic((v_msg).f_data, (v_msg).f_len);
        lin_gc_shutdown();
        exit(((int)(((int64_t)1))));
    }
}

void lin_assert(bool v_cond, lin_T_RtString v_msg) {
    if ((!(v_cond))) {
        lin_test_fail(v_msg);
    }
}

void lin_assert_eq_i64(int64_t v_actual, int64_t v_expected) {
    if ((v_actual != v_expected)) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"AssertEq failed: actual=%lld, expected=%lld"), ((long long)(v_actual)), ((long long)(v_expected)));
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_eq_f64(double v_actual, double v_expected) {
    if ((v_actual != v_expected)) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"AssertEq failed: actual=%g, expected=%g"), v_actual, v_expected);
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_eq_bool(bool v_actual, bool v_expected) {
    if ((v_actual != v_expected)) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            char * _lin_b1 = {0};
            if (v_actual) {
                _lin_b1 = ((char *)"true");
            } else {
                _lin_b1 = ((char *)"false");
            }
            char * v_astr = _lin_b1;
            char * _lin_b2 = {0};
            if (v_expected) {
                _lin_b2 = ((char *)"true");
            } else {
                _lin_b2 = ((char *)"false");
            }
            char * v_estr = _lin_b2;
            snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"AssertEq failed: actual=%s, expected=%s"), v_astr, v_estr);
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_eq_str(lin_T_RtString v_actual, lin_T_RtString v_expected) {
    if ((!(lin_fn_RtStrEq(v_actual, v_expected)))) {
        {
            lin_Arr_CChar_512 v_buf = ((lin_Arr_CChar_512){0});
            char * v_p = ((char *)((v_buf).data));
            int _lin_b1 = {0};
            if (((v_actual).f_len > ((int64_t)180))) {
                _lin_b1 = ((int)(((int64_t)180)));
            } else {
                _lin_b1 = ((int)((v_actual).f_len));
            }
            int v_alen = _lin_b1;
            int _lin_b2 = {0};
            if (((v_expected).f_len > ((int64_t)180))) {
                _lin_b2 = ((int)(((int64_t)180)));
            } else {
                _lin_b2 = ((int)((v_expected).f_len));
            }
            int v_elen = _lin_b2;
            char * _lin_b3 = {0};
            if ((!((((v_actual).f_data) == NULL)))) {
                _lin_b3 = (v_actual).f_data;
            } else {
                _lin_b3 = ((char *)"");
            }
            char * v_ap = _lin_b3;
            char * _lin_b4 = {0};
            if ((!((((v_expected).f_data) == NULL)))) {
                _lin_b4 = (v_expected).f_data;
            } else {
                _lin_b4 = ((char *)"");
            }
            char * v_ep = _lin_b4;
            snprintf(v_p, ((size_t)(((int64_t)512))), ((char *)"AssertEq failed: actual=\"%.*s\", expected=\"%.*s\""), v_alen, v_ap, v_elen, v_ep);
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_ne_i64(int64_t v_actual, int64_t v_expected) {
    if ((v_actual == v_expected)) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"AssertNe failed: both equal %lld"), ((long long)(v_actual)));
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_ne_f64(double v_actual, double v_expected) {
    if ((v_actual == v_expected)) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"AssertNe failed: both equal %g"), v_actual);
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_ne_bool(bool v_actual, bool v_expected) {
    if ((v_actual == v_expected)) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            char * _lin_b1 = {0};
            if (v_actual) {
                _lin_b1 = ((char *)"true");
            } else {
                _lin_b1 = ((char *)"false");
            }
            char * v_astr = _lin_b1;
            snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"AssertNe failed: both equal %s"), v_astr);
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_ne_str(lin_T_RtString v_actual, lin_T_RtString v_expected) {
    if (lin_fn_RtStrEq(v_actual, v_expected)) {
        {
            lin_Arr_CChar_512 v_buf = ((lin_Arr_CChar_512){0});
            char * v_p = ((char *)((v_buf).data));
            int _lin_b1 = {0};
            if (((v_actual).f_len > ((int64_t)200))) {
                _lin_b1 = ((int)(((int64_t)200)));
            } else {
                _lin_b1 = ((int)((v_actual).f_len));
            }
            int v_alen = _lin_b1;
            char * _lin_b2 = {0};
            if ((!((((v_actual).f_data) == NULL)))) {
                _lin_b2 = (v_actual).f_data;
            } else {
                _lin_b2 = ((char *)"");
            }
            char * v_ap = _lin_b2;
            snprintf(v_p, ((size_t)(((int64_t)512))), ((char *)"AssertNe failed: both equal \"%.*s\""), v_alen, v_ap);
            lin_fn_TestFailCstr(v_p);
        }
    }
}

lin_T_RtString lin_test_temp_dir(lin_T_RtString v_testName) {
    lin_T_RtString _lin_b1 = {0};
    {
        if (((v_testName).f_len < ((int64_t)0))) {
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        lin_g_gTestTmpSeq += ((int64_t)1);
        lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
        char * v_p = ((char *)((v_buf).data));
        int64_t v_len = ((int64_t)(snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)".lin/tmp/t_%lld"), ((long long)(lin_g_gTestTmpSeq)))));
        char * v_heap = lin_fn_GcAllocRawBytes((v_len + ((int64_t)1)));
        memcpy(((void *)(v_heap)), ((void *)(v_p)), ((size_t)((v_len + ((int64_t)1)))));
        lin_T_RtString v_dir = lin_fn_RtStrHeap(v_heap, v_len);
        lin_os_mkdir_all(v_dir);
        _lin_b1 = v_dir;
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_bench_keep(void * v_p) {
    {
        lin_g_gBenchSink = v_p;
        __asm__ volatile("" : : : "memory");
        (void)0;
    }
}

void lin_plat_gc_lock(void) {
    {
        pthread_once(((void *)(((uint64_t *)((lin_g_gUnixGcOnce).data)))), ((lin_CF_CFunc_Fn__Unit)lin_fn_UnixInitGcMutex));
        pthread_mutex_lock(((void *)(((uint64_t *)((lin_g_gUnixGcMutex).data)))));
    }
}

void lin_plat_gc_unlock(void) {
    {
        pthread_mutex_unlock(((void *)(((uint64_t *)((lin_g_gUnixGcMutex).data)))));
    }
}

void lin_plat_write_stdout(char * v_data, int64_t v_len, bool v_nl) {
    lin_fn_UnixWriteFdRaw(((int)(((int64_t)1))), v_data, v_len, v_nl);
}

void lin_plat_write_stderr(char * v_data, int64_t v_len, bool v_nl) {
    lin_fn_UnixWriteFdRaw(((int)(((int64_t)2))), v_data, v_len, v_nl);
}

void lin_plat_write_panic(char * v_data, int64_t v_len) {
    {
        char * v_prefix = ((char *)"panic: ");
        lin_plat_write_stderr(v_prefix, ((int64_t)7), false);
        lin_plat_write_stderr(v_data, v_len, true);
    }
}

void lin_plat_flush_stdout(void) {
    {
        fflush(((void *)NULL));
    }
}

void lin_os_write_stdout(lin_T_RtString v_s) {
    {
        lin_plat_write_stdout((v_s).f_data, (v_s).f_len, false);
        fflush(((void *)NULL));
    }
}

lin_T_RtString lin_os_read_stdin_line(void) {
    lin_T_RtString _lin_b1 = {0};
    {
        int64_t v_cap = ((int64_t)128);
        int64_t v_len = ((int64_t)0);
        uint8_t * v_buf = ((uint8_t *)(calloc(((size_t)(((int64_t)1))), ((size_t)(v_cap)))));
        if (((v_buf) == NULL)) {
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        uint8_t v_b = ((uint8_t)(((int64_t)0)));
        while (lin_fn_PlatReadStdinByte((&(v_b)))) {
            if (((v_len + ((int64_t)1)) >= v_cap)) {
                int64_t v_ncap = (v_cap * ((int64_t)2));
                uint8_t * v_nbuf = ((uint8_t *)(realloc(((void *)(v_buf)), ((size_t)(v_ncap)))));
                if (((v_nbuf) == NULL)) {
                    break;
                }
                v_buf = v_nbuf;
                v_cap = v_ncap;
            }
            ((v_buf)[v_len]) = v_b;
            v_len += ((int64_t)1);
            if ((v_b == ((uint8_t)(((int64_t)10))))) {
                break;
            }
        }
        lin_T_RtString v_out = lin_str_from_bytes(v_buf, v_len);
        free(((void *)(v_buf)));
        _lin_b1 = v_out;
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_os_read_stdin_bytes(int64_t v_n) {
    if ((v_n <= ((int64_t)0))) {
        lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
        return _lin_ret;
    }
    lin_T_RtString _lin_b1 = {0};
    {
        fflush(((void *)NULL));
        uint8_t * v_buf = ((uint8_t *)(calloc(((size_t)(((int64_t)1))), ((size_t)(v_n)))));
        if (((v_buf) == NULL)) {
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        int64_t v_got = lin_fn_PlatReadStdinExact(v_buf, v_n);
        lin_T_RtString v_out = lin_str_from_bytes(v_buf, v_got);
        free(((void *)(v_buf)));
        _lin_b1 = v_out;
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_set_args(int v_argc, char * * v_argv) {
    {
        lin_g_gArgc = v_argc;
        lin_g_gArgv = v_argv;
    }
    lin_fn_PlatInitConsoleUtf8();
}

lin_T_RtList * lin_os_args(void) {
    lin_T_RtList * _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        int64_t _lin_b2 = {0};
        if ((((int64_t)(lin_g_gArgc)) > ((int64_t)0))) {
            _lin_b2 = ((int64_t)(lin_g_gArgc));
        } else {
            _lin_b2 = ((int64_t)1);
        }
        int64_t v_cap = _lin_b2;
        lin_T_RtList * v_out = lin_list_new_traced(((size_t)(((int64_t)sizeof(lin_T_RtString)))), v_cap, lin_c_ELEM_STR, ((lin_T_RtTypeDesc *)NULL));
        int64_t v_i = ((int64_t)0);
        while ((v_i < ((int64_t)(lin_g_gArgc)))) {
            char * v_argPtr = ((lin_g_gArgv)[v_i]);
            lin_T_RtString v_s = lin_str_from_cstr(((uint8_t *)(v_argPtr)));
            lin_fn_ListPushRtString(v_out, v_s);
            v_i += ((int64_t)1);
        }
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = v_out;
    }
    lin_T_RtList * _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_os_env(lin_T_RtString v_name) {
    lin_T_RtString _lin_b1 = {0};
    {
        uint8_t * v_cname = lin_str_to_cstr(v_name);
        char * v_val = getenv(((char *)(v_cname)));
        free(((void *)(v_cname)));
        _lin_b1 = lin_str_from_cstr(((uint8_t *)(v_val)));
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_os_read_file(lin_T_RtString v_path) {
    lin_T_RtString _lin_b1 = {0};
    {
        uint8_t * v_cpath = lin_str_to_cstr(v_path);
        void * v_fp = fopen(((char *)(v_cpath)), ((char *)"rb"));
        free(((void *)(v_cpath)));
        if (((v_fp) == NULL)) {
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        fseek(v_fp, ((long)(((int64_t)0))), ((int)(((int64_t)2))));
        int64_t v_sz = ((int64_t)(ftell(v_fp)));
        fseek(v_fp, ((long)(((int64_t)0))), ((int)(((int64_t)0))));
        if ((v_sz <= ((int64_t)0))) {
            fclose(v_fp);
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        uint8_t * v_tmp = ((uint8_t *)(calloc(((size_t)(((int64_t)1))), ((size_t)(v_sz)))));
        if (((v_tmp) == NULL)) {
            fclose(v_fp);
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        int64_t v_n = ((int64_t)(fread(((void *)(v_tmp)), ((size_t)(((int64_t)1))), ((size_t)(v_sz)), v_fp)));
        fclose(v_fp);
        lin_T_RtString v_out = lin_str_from_bytes(v_tmp, v_n);
        free(((void *)(v_tmp)));
        _lin_b1 = v_out;
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_os_write_file(lin_T_RtString v_path, lin_T_RtString v_content) {
    bool _lin_b1 = {0};
    {
        uint8_t * v_cpath = lin_str_to_cstr(v_path);
        void * v_fp = fopen(((char *)(v_cpath)), ((char *)"wb"));
        free(((void *)(v_cpath)));
        if (((v_fp) == NULL)) {
            bool _lin_ret = false;
            return _lin_ret;
        }
        bool v_ok = true;
        if ((((v_content).f_len > ((int64_t)0)) && (!((((v_content).f_data) == NULL))))) {
            int64_t v_n = ((int64_t)(fwrite(((void *)((v_content).f_data)), ((size_t)(((int64_t)1))), ((size_t)((v_content).f_len)), v_fp)));
            v_ok = (v_n == (v_content).f_len);
        }
        fclose(v_fp);
        _lin_b1 = v_ok;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

void * lin_fs_open(lin_T_RtString v_path, lin_T_RtString v_mode) {
    void * _lin_b1 = {0};
    {
        uint8_t * v_cpath = lin_str_to_cstr(v_path);
        uint8_t * v_cmode = lin_str_to_cstr(v_mode);
        void * v_fp = fopen(((char *)(v_cpath)), ((char *)(v_cmode)));
        free(((void *)(v_cpath)));
        free(((void *)(v_cmode)));
        _lin_b1 = v_fp;
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

int64_t lin_fs_write(void * v_fp, lin_T_RtString v_content) {
    if (((v_fp) == NULL)) {
        int64_t _lin_ret = (-((int64_t)1));
        return _lin_ret;
    }
    if ((((v_content).f_len <= ((int64_t)0)) || (((v_content).f_data) == NULL))) {
        int64_t _lin_ret = ((int64_t)0);
        return _lin_ret;
    }
    int64_t _lin_b1 = {0};
    {
        _lin_b1 = ((int64_t)(fwrite(((void *)((v_content).f_data)), ((size_t)(((int64_t)1))), ((size_t)((v_content).f_len)), v_fp)));
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_fs_read_chunk(void * v_fp, int64_t v_cap) {
    if ((((v_fp) == NULL) || (v_cap <= ((int64_t)0)))) {
        lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
        return _lin_ret;
    }
    lin_T_RtString _lin_b1 = {0};
    {
        uint8_t * v_buf = ((uint8_t *)(calloc(((size_t)(((int64_t)1))), ((size_t)(v_cap)))));
        if (((v_buf) == NULL)) {
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        int64_t v_n = ((int64_t)(fread(((void *)(v_buf)), ((size_t)(((int64_t)1))), ((size_t)(v_cap)), v_fp)));
        lin_T_RtString _lin_b2 = {0};
        if ((v_n > ((int64_t)0))) {
            _lin_b2 = lin_str_from_bytes(v_buf, v_n);
        } else {
            _lin_b2 = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
        }
        lin_T_RtString v_out = _lin_b2;
        free(((void *)(v_buf)));
        _lin_b1 = v_out;
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_fs_close(void * v_fp) {
    {
        if ((!(((v_fp) == NULL)))) {
            fclose(v_fp);
        }
    }
}

bool lin_os_is_dir(lin_T_RtString v_path) {
    bool _lin_b1 = {0};
    {
        uint8_t * v_cpath = lin_str_to_cstr(v_path);
        void * v_d = opendir(((char *)(v_cpath)));
        free(((void *)(v_cpath)));
        if ((!(((v_d) == NULL)))) {
            closedir(v_d);
            bool _lin_ret = true;
            return _lin_ret;
        }
        _lin_b1 = false;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtList * lin_os_list_dir(lin_T_RtString v_dir) {
    lin_T_RtList * _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtList * v_out = lin_list_new_traced(((size_t)(((int64_t)sizeof(lin_T_RtString)))), ((int64_t)8), lin_c_ELEM_STR, ((lin_T_RtTypeDesc *)NULL));
        uint8_t * v_cdir = lin_str_to_cstr(v_dir);
        void * v_d = opendir(((char *)(v_cdir)));
        free(((void *)(v_cdir)));
        if ((!(((v_d) == NULL)))) {
            while (true) {
                void * v_ent = readdir(v_d);
                if (((v_ent) == NULL)) {
                    break;
                }
                char * v_dName = ((char *)(((((uint8_t *)(v_ent))) + (lin_fn_UnixDirentNameOff()))));
                if ((!(lin_fn_IsDotOrDotDot(v_dName)))) {
                    lin_fn_ListPushRtString(v_out, lin_str_from_cstr(((uint8_t *)(v_dName))));
                }
            }
            closedir(v_d);
        }
        if (((v_out)->f_len > ((int64_t)1))) {
            lin_fn_PlatSortRtStrings(((lin_T_RtString *)((v_out)->f_data)), (v_out)->f_len);
        }
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = v_out;
    }
    lin_T_RtList * _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_os_mkdir_all(lin_T_RtString v_dir) {
    if (((v_dir).f_len <= ((int64_t)0))) {
        bool _lin_ret = false;
        return _lin_ret;
    }
    {
        uint8_t * v_buf = lin_str_to_cstr(v_dir);
        int64_t v_n = (v_dir).f_len;
        int64_t v_i = ((int64_t)1);
        while ((v_i < v_n)) {
            uint8_t v_ch = ((v_buf)[v_i]);
            if (((v_ch == ((uint8_t)47u)) || (v_ch == ((uint8_t)92u)))) {
                if ((!(((v_i == ((int64_t)2)) && (((v_buf)[((int64_t)1)]) == ((uint8_t)58u)))))) {
                    ((v_buf)[v_i]) = ((uint8_t)(((int64_t)0)));
                    lin_fn_PlatMkdirSingle(((char *)(v_buf)));
                    ((v_buf)[v_i]) = v_ch;
                }
            }
            v_i += ((int64_t)1);
        }
        lin_fn_PlatMkdirSingle(((char *)(v_buf)));
        free(((void *)(v_buf)));
    }
    bool _lin_ret = lin_os_is_dir(v_dir);
    return _lin_ret;
}

bool lin_os_remove(lin_T_RtString v_path) {
    bool _lin_b1 = {0};
    {
        uint8_t * v_cpath = lin_str_to_cstr(v_path);
        bool v_ok = (remove(((char *)(v_cpath))) == ((int)(((int64_t)0))));
        free(((void *)(v_cpath)));
        _lin_b1 = v_ok;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

int64_t lin_os_now_nanos(void) {
    int64_t _lin_b1 = {0};
    {
        lin_Arr_I64_2 v_ts = ((lin_Arr_I64_2){0});
        clock_gettime(((int)(((int64_t)6))), ((int64_t *)((v_ts).data)));
        _lin_b1 = ((((v_ts).data[((int64_t)0)]) * ((int64_t)1000000000)) + ((v_ts).data[((int64_t)1)]));
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

int64_t lin_os_run_cmd(lin_T_RtString v_cmd) {
    int64_t _lin_b1 = {0};
    {
        uint8_t * v_ccmd = lin_str_to_cstr(v_cmd);
        int64_t v_rc = ((int64_t)(system(((char *)(v_ccmd)))));
        free(((void *)(v_ccmd)));
        if ((v_rc < ((int64_t)0))) {
            int64_t _lin_ret = (-((int64_t)1));
            return _lin_ret;
        }
        int64_t v_sig = (v_rc & ((int64_t)0x7F));
        if ((v_sig != ((int64_t)0))) {
            int64_t _lin_ret = (((int64_t)128) + v_sig);
            return _lin_ret;
        }
        _lin_b1 = ((v_rc >> ((int64_t)8)) & ((int64_t)0xFF));
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_os_host_os(void) {
    lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)"macos"), ((int64_t)5));
    return _lin_ret;
}

lin_T_RtString lin_os_host_arch(void) {
    lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)"aarch64"), ((int64_t)7));
    return _lin_ret;
}

void lin_bench_run(char * v_name, lin_CF_CFunc_Fn__Unit v_fn) {
    {
        (v_fn)();
        int64_t v_iters = ((int64_t)1);
        int64_t v_elapsed = ((int64_t)0);
        while (true) {
            int64_t v_t0 = lin_os_now_nanos();
            int64_t v_i = ((int64_t)0);
            while ((v_i < v_iters)) {
                (v_fn)();
                v_i += ((int64_t)1);
            }
            v_elapsed = (lin_os_now_nanos() - v_t0);
            if (((v_elapsed >= ((int64_t)200000000)) || (v_iters >= ((int64_t)100000000)))) {
                break;
            }
            v_iters *= ((int64_t)2);
        }
        if ((v_elapsed <= ((int64_t)0))) {
            v_elapsed = ((int64_t)1);
        }
        int64_t v_nsPerOp = ((v_elapsed) / (v_iters));
        printf(((char *)"BENCH %-32s %10lld ops %10lld ns/op\n"), v_name, ((long long)(v_iters)), ((long long)(v_nsPerOp)));
        fflush(((void *)NULL));
    }
}

void lin_bench_iter(lin_T_RtString v_name, int64_t v_bytesPerOp, lin_CF_CFunc_Fn_RawPtr__CVoid__Unit v_fn, void * v_env) {
    {
        (v_fn)(v_env);
        int64_t v_iters = ((int64_t)1);
        int64_t v_elapsed = ((int64_t)0);
        while (true) {
            int64_t v_t0 = lin_os_now_nanos();
            int64_t v_i = ((int64_t)0);
            while ((v_i < v_iters)) {
                (v_fn)(v_env);
                v_i += ((int64_t)1);
            }
            v_elapsed = (lin_os_now_nanos() - v_t0);
            if (((v_elapsed >= ((int64_t)200000000)) || (v_iters >= ((int64_t)100000000)))) {
                break;
            }
            v_iters *= ((int64_t)2);
        }
        if ((v_elapsed <= ((int64_t)0))) {
            v_elapsed = ((int64_t)1);
        }
        int64_t v_nsPerOp = ((v_elapsed) / (v_iters));
        int _lin_b1 = {0};
        if (((v_name).f_len > ((int64_t)0))) {
            _lin_b1 = ((int)((v_name).f_len));
        } else {
            _lin_b1 = ((int)(((int64_t)0)));
        }
        int v_nLen = _lin_b1;
        char * _lin_b2 = {0};
        if ((!((((v_name).f_data) == NULL)))) {
            _lin_b2 = (v_name).f_data;
        } else {
            _lin_b2 = ((char *)"");
        }
        char * v_nPtr = _lin_b2;
        if ((v_bytesPerOp > ((int64_t)0))) {
            double v_mbPerSec = (((((double)(v_bytesPerOp)) * ((double)(v_iters))) * ((double)1000000000.0)) / (((double)1048576.0) * ((double)(v_elapsed))));
            printf(((char *)"BENCH %-32.*s %10lld ops %10lld ns/op %8.1f MB/s\n"), v_nLen, v_nPtr, ((long long)(v_iters)), ((long long)(v_nsPerOp)), v_mbPerSec);
        } else {
            printf(((char *)"BENCH %-32.*s %10lld ops %10lld ns/op\n"), v_nLen, v_nPtr, ((long long)(v_iters)), ((long long)(v_nsPerOp)));
        }
        fflush(((void *)NULL));
    }
}

void * lin_plat_mutex_create(void) {
    void * _lin_b1 = {0};
    {
        void * v_m = calloc(((size_t)(((int64_t)1))), ((size_t)(((int64_t)64))));
        if ((!(((v_m) == NULL)))) {
            pthread_mutex_init(v_m, ((void *)NULL));
        }
        _lin_b1 = v_m;
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_plat_mutex_lock(void * v_m) {
    {
        if ((!(((v_m) == NULL)))) {
            pthread_mutex_lock(v_m);
        }
    }
}

void lin_plat_mutex_unlock(void * v_m) {
    {
        if ((!(((v_m) == NULL)))) {
            pthread_mutex_unlock(v_m);
        }
    }
}

void * lin_plat_chan_create(void) {
    void * _lin_b1 = {0};
    {
        lin_T_RtUnixChanSync * v_s = ((lin_T_RtUnixChanSync *)(calloc(((size_t)(((int64_t)1))), ((size_t)(((int64_t)sizeof(lin_T_RtUnixChanSync)))))));
        if ((!(((v_s) == NULL)))) {
            pthread_mutex_init(((void *)((&((v_s)->f_mu)))), ((void *)NULL));
            pthread_cond_init(((void *)((&((v_s)->f_notEmpty)))), ((void *)NULL));
            pthread_cond_init(((void *)((&((v_s)->f_notFull)))), ((void *)NULL));
        }
        _lin_b1 = ((void *)(v_s));
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_plat_chan_lock(void * v_s) {
    {
        lin_T_RtUnixChanSync * v_p = ((lin_T_RtUnixChanSync *)(v_s));
        pthread_mutex_lock(((void *)((&((v_p)->f_mu)))));
    }
}

void lin_plat_chan_unlock(void * v_s) {
    {
        lin_T_RtUnixChanSync * v_p = ((lin_T_RtUnixChanSync *)(v_s));
        pthread_mutex_unlock(((void *)((&((v_p)->f_mu)))));
    }
}

void lin_plat_chan_wait_not_empty(void * v_s) {
    {
        lin_T_RtUnixChanSync * v_p = ((lin_T_RtUnixChanSync *)(v_s));
        pthread_cond_wait(((void *)((&((v_p)->f_notEmpty)))), ((void *)((&((v_p)->f_mu)))));
    }
}

void lin_plat_chan_wait_not_full(void * v_s) {
    {
        lin_T_RtUnixChanSync * v_p = ((lin_T_RtUnixChanSync *)(v_s));
        pthread_cond_wait(((void *)((&((v_p)->f_notFull)))), ((void *)((&((v_p)->f_mu)))));
    }
}

void lin_plat_chan_signal_not_empty(void * v_s) {
    {
        lin_T_RtUnixChanSync * v_p = ((lin_T_RtUnixChanSync *)(v_s));
        pthread_cond_signal(((void *)((&((v_p)->f_notEmpty)))));
    }
}

void lin_plat_chan_signal_not_full(void * v_s) {
    {
        lin_T_RtUnixChanSync * v_p = ((lin_T_RtUnixChanSync *)(v_s));
        pthread_cond_signal(((void *)((&((v_p)->f_notFull)))));
    }
}

void lin_plat_chan_broadcast_all(void * v_s) {
    {
        lin_T_RtUnixChanSync * v_p = ((lin_T_RtUnixChanSync *)(v_s));
        pthread_cond_broadcast(((void *)((&((v_p)->f_notEmpty)))));
        pthread_cond_broadcast(((void *)((&((v_p)->f_notFull)))));
    }
}

void * lin_plat_cond_create(void) {
    void * _lin_b1 = {0};
    {
        void * v_c = calloc(((size_t)(((int64_t)1))), ((size_t)(((int64_t)64))));
        if ((!(((v_c) == NULL)))) {
            pthread_cond_init(v_c, ((void *)NULL));
        }
        _lin_b1 = v_c;
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_plat_cond_wait(void * v_c, void * v_lock) {
    {
        if (((!(((v_c) == NULL))) && (!(((v_lock) == NULL))))) {
            pthread_cond_wait(v_c, v_lock);
        }
    }
}

void lin_plat_cond_signal(void * v_c) {
    {
        if ((!(((v_c) == NULL)))) {
            pthread_cond_signal(v_c);
        }
    }
}

void * lin_plat_thread_spawn(void * v_taskPtr) {
    void * _lin_b1 = {0};
    {
        void * v_tid = ((void *)NULL);
        int v_rc = pthread_create((&(v_tid)), ((void *)NULL), ((lin_CF_CFunc_Fn_RawPtr__CVoid__RawPtr__CVoid)lin_fn_UnixThreadEntry), v_taskPtr);
        if ((v_rc != ((int)(((int64_t)0))))) {
            void * _lin_ret = ((void *)NULL);
            return _lin_ret;
        }
        _lin_b1 = v_tid;
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_plat_thread_join(void * v_handle) {
    {
        if ((!(((v_handle) == NULL)))) {
            pthread_join(v_handle, ((void * *)NULL));
        }
    }
}

lin_T_RtString lin_str_concat(lin_T_RtString v_a, lin_T_RtString v_b) {
    lin_T_RtString _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        int64_t v_total = ((v_a).f_len + (v_b).f_len);
        char * v_buf = lin_fn_GcAllocRawBytes((v_total + ((int64_t)1)));
        if (((v_a).f_len > ((int64_t)0))) {
            memcpy(((void *)(v_buf)), ((void *)((v_a).f_data)), ((size_t)((v_a).f_len)));
        }
        if (((v_b).f_len > ((int64_t)0))) {
            memcpy(((void *)(((v_buf) + ((v_a).f_len)))), ((void *)((v_b).f_data)), ((size_t)((v_b).f_len)));
        }
        ((v_buf)[v_total]) = ((char)(((int64_t)0)));
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = lin_fn_RtStrHeap(v_buf, v_total);
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

uint8_t lin_str_byte_at(lin_T_RtString v_s, int64_t v_idx) {
    uint8_t _lin_b1 = {0};
    {
        if (((v_idx < ((int64_t)0)) || (v_idx >= (v_s).f_len))) {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            int v_n = snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"string index %lld out of bounds (len %lld)"), ((long long)(v_idx)), ((long long)((v_s).f_len)));
            lin_panic(lin_fn_RtStrLit(v_p, ((int64_t)(v_n))));
        }
        _lin_b1 = ((((uint8_t *)((v_s).f_data)))[v_idx]);
    }
    uint8_t _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_str_slice(lin_T_RtString v_s, int64_t v_startIn, int64_t v_endIn) {
    int64_t v_start = v_startIn;
    int64_t v_end = v_endIn;
    if ((v_start < ((int64_t)0))) {
        v_start = ((int64_t)0);
    }
    if ((v_end > (v_s).f_len)) {
        v_end = (v_s).f_len;
    }
    if ((v_start > v_end)) {
        v_start = v_end;
    }
    int64_t v_n = (v_end - v_start);
    if ((v_n == ((int64_t)0))) {
        lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
        return _lin_ret;
    }
    lin_T_RtString _lin_b1 = {0};
    {
        if (((v_s).f_heap == ((uint8_t)(((int64_t)0))))) {
            lin_T_RtString _lin_ret = lin_fn_RtStrLit((((v_s).f_data) + (v_start)), v_n);
            return _lin_ret;
        }
        char * v_buf = lin_fn_GcAllocRawBytes((v_n + ((int64_t)1)));
        memcpy(((void *)(v_buf)), ((void *)((((v_s).f_data) + (v_start)))), ((size_t)(v_n)));
        ((v_buf)[v_n]) = ((char)(((int64_t)0)));
        _lin_b1 = lin_fn_RtStrHeap(v_buf, v_n);
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_str_contains(lin_T_RtString v_s, lin_T_RtString v_sub) {
    if (((v_sub).f_len == ((int64_t)0))) {
        bool _lin_ret = true;
        return _lin_ret;
    }
    if (((v_sub).f_len > (v_s).f_len)) {
        bool _lin_ret = false;
        return _lin_ret;
    }
    bool _lin_b1 = {0};
    {
        int64_t v_i = ((int64_t)0);
        while ((v_i <= ((v_s).f_len - (v_sub).f_len))) {
            if ((memcmp(((void *)((((v_s).f_data) + (v_i)))), ((void *)((v_sub).f_data)), ((size_t)((v_sub).f_len))) == ((int)(((int64_t)0))))) {
                bool _lin_ret = true;
                return _lin_ret;
            }
            v_i += ((int64_t)1);
        }
        _lin_b1 = false;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_i64_to_str(int64_t v_n) {
    lin_T_RtString _lin_b1 = {0};
    {
        lin_Arr_CChar_32 v_tmp = ((lin_Arr_CChar_32){0});
        char * v_p = ((char *)((v_tmp).data));
        int64_t v_len = ((int64_t)(snprintf(v_p, ((size_t)(((int64_t)32))), ((char *)"%lld"), ((long long)(v_n)))));
        char * v_buf = lin_fn_GcAllocRawBytes((v_len + ((int64_t)1)));
        memcpy(((void *)(v_buf)), ((void *)(v_p)), ((size_t)((v_len + ((int64_t)1)))));
        _lin_b1 = lin_fn_RtStrHeap(v_buf, v_len);
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

void * lin_raw_alloc(int64_t v_bytes) {
    int64_t _lin_b1 = {0};
    if ((v_bytes <= ((int64_t)0))) {
        _lin_b1 = ((int64_t)1);
    } else {
        _lin_b1 = v_bytes;
    }
    int64_t v_sz = _lin_b1;
    void * _lin_ret = calloc(((size_t)(((int64_t)1))), ((size_t)(v_sz)));
    return _lin_ret;
}

void lin_raw_free(void * v_ptr) {
    free(v_ptr);
}

uint8_t * lin_str_as_raw_ptr(lin_T_RtString v_s) {
    uint8_t * _lin_ret = ((uint8_t *)((v_s).f_data));
    return _lin_ret;
}

uint8_t * lin_str_to_cstr(lin_T_RtString v_s) {
    int64_t _lin_b1 = {0};
    if (((v_s).f_len > ((int64_t)0))) {
        _lin_b1 = (v_s).f_len;
    } else {
        _lin_b1 = ((int64_t)0);
    }
    int64_t v_n = _lin_b1;
    uint8_t * _lin_b2 = {0};
    {
        uint8_t * v_buf = ((uint8_t *)(calloc(((size_t)(((int64_t)1))), ((size_t)((v_n + ((int64_t)1)))))));
        if (((v_buf) == NULL)) {
            char * v_msg = ((char *)"lin runtime: out of memory in ToCString\n");
            lin_plat_write_stderr(v_msg, ((int64_t)(strlen(v_msg))), false);
            abort();
        }
        if (((v_n > ((int64_t)0)) && (!((((v_s).f_data) == NULL))))) {
            memcpy(((void *)(v_buf)), ((void *)((v_s).f_data)), ((size_t)(v_n)));
        }
        ((v_buf)[v_n]) = ((uint8_t)(((int64_t)0)));
        _lin_b2 = v_buf;
    }
    uint8_t * _lin_ret = _lin_b2;
    return _lin_ret;
}

lin_T_RtString lin_str_from_cstr(uint8_t * v_p) {
    if (((v_p) == NULL)) {
        lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
        return _lin_ret;
    }
    lin_T_RtString _lin_b1 = {0};
    {
        int64_t v_len = ((int64_t)(strlen(((char *)(v_p)))));
        _lin_b1 = lin_str_from_bytes(v_p, v_len);
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_str_from_bytes(uint8_t * v_p, int64_t v_len) {
    if ((((v_p) == NULL) || (v_len <= ((int64_t)0)))) {
        lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
        return _lin_ret;
    }
    lin_T_RtString _lin_b1 = {0};
    {
        char * v_buf = lin_fn_GcAllocRawBytes((v_len + ((int64_t)1)));
        memcpy(((void *)(v_buf)), ((void *)(v_p)), ((size_t)(v_len)));
        ((v_buf)[v_len]) = ((char)(((int64_t)0)));
        _lin_b1 = lin_fn_RtStrHeap(v_buf, v_len);
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtStringBuilder * lin_sb_new(void) {
    lin_T_RtStringBuilder * _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtStringBuilder * v_sb = ((lin_T_RtStringBuilder *)(lin_fn_GcAllocRaw((&(lin_g_gSbDesc)), ((size_t)(((int64_t)sizeof(lin_T_RtStringBuilder)))))));
        int64_t v_cap = ((int64_t)32);
        char * v_data = lin_fn_GcAllocRawBytes(v_cap);
        (*(v_sb)) = ((lin_T_RtStringBuilder){ .f_data = v_data, .f_len = ((int64_t)0), .f_cap = v_cap });
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = v_sb;
    }
    lin_T_RtStringBuilder * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_sb_append(lin_T_RtStringBuilder * v_sbPtr, lin_T_RtString v_s) {
    if (((v_s).f_len <= ((int64_t)0))) {
        return;
    }
    {
        lin_fn_SbGrow(v_sbPtr, (v_s).f_len);
        lin_T_RtStringBuilder v_sb = (*(v_sbPtr));
        memcpy(((void *)((((v_sb).f_data) + ((v_sb).f_len)))), ((void *)((v_s).f_data)), ((size_t)((v_s).f_len)));
        (v_sb).f_len += (v_s).f_len;
        (*(v_sbPtr)) = v_sb;
    }
}

void lin_sb_append_i64(lin_T_RtStringBuilder * v_sbPtr, int64_t v_n) {
    {
        lin_Arr_CChar_32 v_tmp = ((lin_Arr_CChar_32){0});
        char * v_p = ((char *)((v_tmp).data));
        int64_t v_len = ((int64_t)(snprintf(v_p, ((size_t)(((int64_t)32))), ((char *)"%lld"), ((long long)(v_n)))));
        lin_fn_SbAppendCstrLen(v_sbPtr, v_p, v_len);
    }
}

void lin_sb_append_u64(lin_T_RtStringBuilder * v_sbPtr, uint64_t v_n) {
    {
        lin_Arr_CChar_32 v_tmp = ((lin_Arr_CChar_32){0});
        char * v_p = ((char *)((v_tmp).data));
        int64_t v_len = ((int64_t)(snprintf(v_p, ((size_t)(((int64_t)32))), ((char *)"%llu"), ((unsigned long long)(v_n)))));
        lin_fn_SbAppendCstrLen(v_sbPtr, v_p, v_len);
    }
}

void lin_sb_append_f64(lin_T_RtStringBuilder * v_sbPtr, double v_v) {
    {
        lin_Arr_CChar_64 v_tmp = ((lin_Arr_CChar_64){0});
        char * v_p = ((char *)((v_tmp).data));
        int64_t v_len = ((int64_t)(snprintf(v_p, ((size_t)(((int64_t)64))), ((char *)"%.15g"), v_v)));
        lin_fn_SbAppendCstrLen(v_sbPtr, v_p, v_len);
    }
}

void lin_sb_append_bool(lin_T_RtStringBuilder * v_sbPtr, bool v_b) {
    if (v_b) {
        lin_fn_SbAppendCstrLen(v_sbPtr, ((char *)"true"), ((int64_t)4));
    } else {
        lin_fn_SbAppendCstrLen(v_sbPtr, ((char *)"false"), ((int64_t)5));
    }
}

void lin_sb_append_char(lin_T_RtStringBuilder * v_sbPtr, uint32_t v_c) {
    {
        lin_fn_SbGrow(v_sbPtr, ((int64_t)1));
        lin_T_RtStringBuilder v_sb = (*(v_sbPtr));
        (((v_sb).f_data)[(v_sb).f_len]) = ((char)(((uint8_t)(v_c))));
        (v_sb).f_len += ((int64_t)1);
        (*(v_sbPtr)) = v_sb;
    }
}

void lin_sb_append_rune(lin_T_RtStringBuilder * v_sbPtr, uint32_t v_cp) {
    {
        lin_Arr_CChar_4 v_buf = ((lin_Arr_CChar_4){0});
        char * v_p = ((char *)((v_buf).data));
        uint64_t v_v = ((uint64_t)(v_cp));
        int64_t v_len = ((int64_t)0);
        if ((v_v <= ((uint64_t)0x7FULL))) {
            (*(v_p)) = ((char)(((uint8_t)(v_v))));
            v_len = ((int64_t)1);
        } else {
            if ((v_v <= ((uint64_t)0x7FFULL))) {
                ((v_p)[((int64_t)0)]) = ((char)(((uint8_t)((((uint64_t)0xC0ULL) | (v_v >> ((int64_t)6)))))));
                ((v_p)[((int64_t)1)]) = ((char)(((uint8_t)((((uint64_t)0x80ULL) | (v_v & ((uint64_t)0x3FULL)))))));
                v_len = ((int64_t)2);
            } else {
                if ((v_v <= ((uint64_t)0xFFFFULL))) {
                    ((v_p)[((int64_t)0)]) = ((char)(((uint8_t)((((uint64_t)0xE0ULL) | (v_v >> ((int64_t)12)))))));
                    ((v_p)[((int64_t)1)]) = ((char)(((uint8_t)((((uint64_t)0x80ULL) | ((v_v >> ((int64_t)6)) & ((uint64_t)0x3FULL)))))));
                    ((v_p)[((int64_t)2)]) = ((char)(((uint8_t)((((uint64_t)0x80ULL) | (v_v & ((uint64_t)0x3FULL)))))));
                    v_len = ((int64_t)3);
                } else {
                    if ((v_v <= ((uint64_t)0x10FFFFULL))) {
                        ((v_p)[((int64_t)0)]) = ((char)(((uint8_t)((((uint64_t)0xF0ULL) | (v_v >> ((int64_t)18)))))));
                        ((v_p)[((int64_t)1)]) = ((char)(((uint8_t)((((uint64_t)0x80ULL) | ((v_v >> ((int64_t)12)) & ((uint64_t)0x3FULL)))))));
                        ((v_p)[((int64_t)2)]) = ((char)(((uint8_t)((((uint64_t)0x80ULL) | ((v_v >> ((int64_t)6)) & ((uint64_t)0x3FULL)))))));
                        ((v_p)[((int64_t)3)]) = ((char)(((uint8_t)((((uint64_t)0x80ULL) | (v_v & ((uint64_t)0x3FULL)))))));
                        v_len = ((int64_t)4);
                    } else {
                        (*(v_p)) = ((char)(((int64_t)63)));
                        v_len = ((int64_t)1);
                    }
                }
            }
        }
        lin_fn_SbAppendCstrLen(v_sbPtr, v_p, v_len);
    }
}

int64_t lin_sb_len(lin_T_RtStringBuilder * v_sbPtr) {
    int64_t _lin_ret = (v_sbPtr)->f_len;
    return _lin_ret;
}

lin_T_RtString lin_sb_build(lin_T_RtStringBuilder * v_sbPtr) {
    lin_T_RtString _lin_b1 = {0};
    {
        lin_T_RtStringBuilder v_sb = (*(v_sbPtr));
        char * v_buf = lin_fn_GcAllocRawBytes(((v_sb).f_len + ((int64_t)1)));
        if (((v_sb).f_len > ((int64_t)0))) {
            memcpy(((void *)(v_buf)), ((void *)((v_sb).f_data)), ((size_t)((v_sb).f_len)));
        }
        ((v_buf)[(v_sb).f_len]) = ((char)(((int64_t)0)));
        _lin_b1 = lin_fn_RtStrHeap(v_buf, (v_sb).f_len);
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_print_i64(int64_t v_v, bool v_nl) {
    {
        if (v_nl) {
            printf(((char *)"%lld\n"), ((long long)(v_v)));
        } else {
            printf(((char *)"%lld"), ((long long)(v_v)));
        }
    }
}

void lin_print_u64(uint64_t v_v, bool v_nl) {
    {
        if (v_nl) {
            printf(((char *)"%llu\n"), ((unsigned long long)(v_v)));
        } else {
            printf(((char *)"%llu"), ((unsigned long long)(v_v)));
        }
    }
}

void lin_print_f64(double v_v, bool v_nl) {
    {
        if (v_nl) {
            printf(((char *)"%g\n"), v_v);
        } else {
            printf(((char *)"%g"), v_v);
        }
    }
}

void lin_print_bool(bool v_v, bool v_nl) {
    {
        if (v_v) {
            lin_plat_write_stdout(((char *)"true"), ((int64_t)4), v_nl);
        } else {
            lin_plat_write_stdout(((char *)"false"), ((int64_t)5), v_nl);
        }
    }
}

void lin_print_char(uint32_t v_v, bool v_nl) {
    {
        if ((((int64_t)(v_v)) < ((int64_t)0x80))) {
            if (v_nl) {
                printf(((char *)"%c\n"), ((int)(v_v)));
            } else {
                printf(((char *)"%c"), ((int)(v_v)));
            }
        } else {
            if (v_nl) {
                printf(((char *)"\\u{%X}\n"), ((unsigned int)(v_v)));
            } else {
                printf(((char *)"\\u{%X}"), ((unsigned int)(v_v)));
            }
        }
    }
}

void lin_print_str(lin_T_RtString v_s, bool v_nl) {
    lin_plat_write_stdout((v_s).f_data, (v_s).f_len, v_nl);
}

lin_T_RtMutex * lin_mutex_new_traced(size_t v_valSizeIn, void * v_initVal, int v_valKind, lin_T_RtTypeDesc * v_valDesc) {
    lin_T_RtMutex * _lin_b1 = {0};
    {
        size_t _lin_b2 = {0};
        if ((((int64_t)(v_valSizeIn)) > ((int64_t)0))) {
            _lin_b2 = v_valSizeIn;
        } else {
            _lin_b2 = ((size_t)(((int64_t)1)));
        }
        size_t v_vsz = _lin_b2;
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtMutex * v_mPtr = ((lin_T_RtMutex *)(lin_fn_GcAllocRaw((&(lin_g_gMutexDesc)), ((size_t)(((int64_t)sizeof(lin_T_RtMutex)))))));
        void * v_valBuf = lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), v_vsz);
        if ((!(((v_initVal) == NULL)))) {
            memcpy(v_valBuf, v_initVal, v_vsz);
        }
        void * v_osLock = lin_plat_mutex_create();
        (*(v_mPtr)) = ((lin_T_RtMutex){ .f_val = v_valBuf, .f_valSize = v_vsz, .f_valKind = v_valKind, .f_valDesc = v_valDesc, .f_osLock = v_osLock });
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = v_mPtr;
    }
    lin_T_RtMutex * _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtMutex * lin_mutex_new(void) {
    lin_T_RtMutex * _lin_ret = lin_mutex_new_traced(((size_t)(((int64_t)1))), ((void *)NULL), lin_c_ELEM_RAW, ((lin_T_RtTypeDesc *)NULL));
    return _lin_ret;
}

void * lin_mutex_val_ptr(lin_T_RtMutex * v_mPtr) {
    void * _lin_ret = (v_mPtr)->f_val;
    return _lin_ret;
}

void lin_mutex_lock(lin_T_RtMutex * v_mPtr) {
    lin_plat_mutex_lock((v_mPtr)->f_osLock);
}

void lin_mutex_unlock(lin_T_RtMutex * v_mPtr) {
    lin_plat_mutex_unlock((v_mPtr)->f_osLock);
}

lin_T_RtChannel * lin_chan_new_traced(size_t v_elemSizeIn, int64_t v_capIn, int v_elemKind, lin_T_RtTypeDesc * v_elemDesc) {
    int64_t _lin_b1 = {0};
    if ((v_capIn <= ((int64_t)0))) {
        _lin_b1 = ((int64_t)1);
    } else {
        _lin_b1 = v_capIn;
    }
    int64_t v_cap = _lin_b1;
    size_t _lin_b2 = {0};
    if ((((int64_t)(v_elemSizeIn)) <= ((int64_t)0))) {
        _lin_b2 = ((size_t)(((int64_t)1)));
    } else {
        _lin_b2 = v_elemSizeIn;
    }
    size_t v_esz = _lin_b2;
    lin_T_RtChannel * _lin_b3 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtChannel * v_chPtr = ((lin_T_RtChannel *)(lin_fn_GcAllocRaw((&(lin_g_gChanDesc)), ((size_t)(((int64_t)sizeof(lin_T_RtChannel)))))));
        uint8_t * v_buf = ((uint8_t *)(lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)((((int64_t)(v_esz)) * v_cap))))));
        void * v_osSync = lin_plat_chan_create();
        (*(v_chPtr)) = ((lin_T_RtChannel){ .f_buf = v_buf, .f_cap = v_cap, .f_head = ((int64_t)0), .f_count = ((int64_t)0), .f_elemSize = v_esz, .f_elemKind = v_elemKind, .f_elemDesc = v_elemDesc, .f_closed = false, .f_osSync = v_osSync, .f_waiters = ((lin_T_RtChanWaitNode *)NULL) });
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b3 = v_chPtr;
    }
    lin_T_RtChannel * _lin_ret = _lin_b3;
    return _lin_ret;
}

bool lin_chan_send_res(lin_T_RtChannel * v_chPtr, void * v_val) {
    bool _lin_b1 = {0};
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        while (((!((v_chPtr)->f_closed)) && ((v_chPtr)->f_count >= (v_chPtr)->f_cap))) {
            lin_plat_chan_wait_not_full(v_osSync);
        }
        lin_T_RtChannel v_ch = (*(v_chPtr));
        if ((v_ch).f_closed) {
            lin_plat_chan_unlock(v_osSync);
            bool _lin_ret = false;
            return _lin_ret;
        }
        int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
        int64_t v_tail = ((((v_ch).f_head + (v_ch).f_count)) % ((v_ch).f_cap));
        memcpy(((void *)((((v_ch).f_buf) + ((v_esz * v_tail))))), v_val, (v_ch).f_elemSize);
        (v_ch).f_count += ((int64_t)1);
        (*(v_chPtr)) = v_ch;
        lin_plat_chan_signal_not_empty(v_osSync);
        lin_fn_NotifyChanWaiters(v_chPtr);
        lin_plat_chan_unlock(v_osSync);
        _lin_b1 = true;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

int lin_chan_try_send(lin_T_RtChannel * v_chPtr, void * v_val) {
    int _lin_b1 = {0};
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        lin_T_RtChannel v_ch = (*(v_chPtr));
        if ((v_ch).f_closed) {
            lin_plat_chan_unlock(v_osSync);
            int _lin_ret = ((int)(((int64_t)2)));
            return _lin_ret;
        }
        if (((v_ch).f_count >= (v_ch).f_cap)) {
            lin_plat_chan_unlock(v_osSync);
            int _lin_ret = ((int)(((int64_t)1)));
            return _lin_ret;
        }
        int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
        int64_t v_tail = ((((v_ch).f_head + (v_ch).f_count)) % ((v_ch).f_cap));
        memcpy(((void *)((((v_ch).f_buf) + ((v_esz * v_tail))))), v_val, (v_ch).f_elemSize);
        (v_ch).f_count += ((int64_t)1);
        (*(v_chPtr)) = v_ch;
        lin_plat_chan_signal_not_empty(v_osSync);
        lin_fn_NotifyChanWaiters(v_chPtr);
        lin_plat_chan_unlock(v_osSync);
        _lin_b1 = ((int)(((int64_t)0)));
    }
    int _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_chan_recv(lin_T_RtChannel * v_chPtr, void * v_outVal) {
    bool _lin_b1 = {0};
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        while ((((v_chPtr)->f_count == ((int64_t)0)) && (!((v_chPtr)->f_closed)))) {
            lin_plat_chan_wait_not_empty(v_osSync);
        }
        lin_T_RtChannel v_ch = (*(v_chPtr));
        if (((v_ch).f_count == ((int64_t)0))) {
            memset(v_outVal, ((int)(((int64_t)0))), (v_ch).f_elemSize);
            lin_plat_chan_unlock(v_osSync);
            bool _lin_ret = false;
            return _lin_ret;
        }
        int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
        memcpy(v_outVal, ((void *)((((v_ch).f_buf) + ((v_esz * (v_ch).f_head))))), (v_ch).f_elemSize);
        (v_ch).f_head = ((((v_ch).f_head + ((int64_t)1))) % ((v_ch).f_cap));
        (v_ch).f_count -= ((int64_t)1);
        (*(v_chPtr)) = v_ch;
        lin_plat_chan_signal_not_full(v_osSync);
        lin_fn_NotifyChanWaiters(v_chPtr);
        lin_plat_chan_unlock(v_osSync);
        _lin_b1 = true;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

int lin_chan_try_recv(lin_T_RtChannel * v_chPtr, void * v_outVal) {
    int _lin_b1 = {0};
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        lin_T_RtChannel v_ch = (*(v_chPtr));
        if (((v_ch).f_count == ((int64_t)0))) {
            memset(v_outVal, ((int)(((int64_t)0))), (v_ch).f_elemSize);
            bool v_isCl = (v_ch).f_closed;
            lin_plat_chan_unlock(v_osSync);
            int _lin_b2 = {0};
            if (v_isCl) {
                _lin_b2 = ((int)(((int64_t)2)));
            } else {
                _lin_b2 = ((int)(((int64_t)1)));
            }
            int _lin_ret = _lin_b2;
            return _lin_ret;
        }
        int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
        memcpy(v_outVal, ((void *)((((v_ch).f_buf) + ((v_esz * (v_ch).f_head))))), (v_ch).f_elemSize);
        (v_ch).f_head = ((((v_ch).f_head + ((int64_t)1))) % ((v_ch).f_cap));
        (v_ch).f_count -= ((int64_t)1);
        (*(v_chPtr)) = v_ch;
        lin_plat_chan_signal_not_full(v_osSync);
        lin_fn_NotifyChanWaiters(v_chPtr);
        lin_plat_chan_unlock(v_osSync);
        _lin_b1 = ((int)(((int64_t)0)));
    }
    int _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_chan_close(lin_T_RtChannel * v_chPtr) {
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        if ((!((v_chPtr)->f_closed))) {
            (v_chPtr)->f_closed = true;
            lin_plat_chan_broadcast_all(v_osSync);
            lin_fn_NotifyChanWaiters(v_chPtr);
        }
        lin_plat_chan_unlock(v_osSync);
    }
}

int64_t lin_chan_len(lin_T_RtChannel * v_chPtr) {
    int64_t _lin_b1 = {0};
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        int64_t v_n = (v_chPtr)->f_count;
        lin_plat_chan_unlock(v_osSync);
        _lin_b1 = v_n;
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

int64_t lin_chan_cap(lin_T_RtChannel * v_chPtr) {
    int64_t _lin_b1 = {0};
    {
        _lin_b1 = (v_chPtr)->f_cap;
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_chan_is_closed(lin_T_RtChannel * v_chPtr) {
    bool _lin_b1 = {0};
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        bool v_c = (v_chPtr)->f_closed;
        lin_plat_chan_unlock(v_osSync);
        _lin_b1 = v_c;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

int64_t lin_chan_select(lin_T_RtSelectCase * v_casesPtr, int64_t v_count, bool v_hasDefault, bool * v_outOk) {
    int64_t _lin_b1 = {0};
    {
        if (((v_count <= ((int64_t)0)) || ((v_casesPtr) == NULL))) {
            if ((!(((v_outOk) == NULL)))) {
                (*(v_outOk)) = false;
            }
            if (v_hasDefault) {
                int64_t _lin_ret = (-((int64_t)1));
                return _lin_ret;
            }
            lin_T_RtSelectSignal * v_sig = lin_fn_EnsureSelectSignal();
            lin_plat_mutex_lock((v_sig)->f_lock);
            (v_sig)->f_notified = false;
            while ((!((v_sig)->f_notified))) {
                lin_plat_cond_wait((v_sig)->f_cond, (v_sig)->f_lock);
            }
            lin_plat_mutex_unlock((v_sig)->f_lock);
            int64_t _lin_ret = (-((int64_t)1));
            return _lin_ret;
        }
        if ((v_count <= ((int64_t)64))) {
            lin_Arr_RawPtr__RtChannel_64 v_uniqBuf = ((lin_Arr_RawPtr__RtChannel_64){0});
            lin_Arr_RtChanWaitNode_64 v_waitBuf = ((lin_Arr_RtChanWaitNode_64){0});
            int64_t _lin_ret = lin_fn_SelectRunWithBufs(v_casesPtr, v_count, v_hasDefault, v_outOk, ((lin_T_RtChannel * *)((v_uniqBuf).data)), ((lin_T_RtChanWaitNode *)((v_waitBuf).data)));
            return _lin_ret;
        }
        lin_T_RtChannel * * v_uniqHeap = ((lin_T_RtChannel * *)(calloc(((size_t)(v_count)), ((size_t)(((int64_t)sizeof(lin_T_RtChannel *)))))));
        lin_T_RtChanWaitNode * v_waitHeap = ((lin_T_RtChanWaitNode *)(calloc(((size_t)(v_count)), ((size_t)(((int64_t)sizeof(lin_T_RtChanWaitNode)))))));
        int64_t v_res = lin_fn_SelectRunWithBufs(v_casesPtr, v_count, v_hasDefault, v_outOk, v_uniqHeap, v_waitHeap);
        free(((void *)(v_uniqHeap)));
        free(((void *)(v_waitHeap)));
        _lin_b1 = v_res;
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_rt_task_run_and_cleanup(void * v_rawTask) {
    {
        lin_T_RtTask * v_tPtr = ((lin_T_RtTask *)(v_rawTask));
        lin_gc_top_frame = ((lin_T_RtGcRootFrame *)NULL);
        lin_fn_DeferResetThread();
        lin_g_gGcInhibit = ((int)(((int64_t)0)));
        lin_T_RtString v_errMsg = lin_fn_RtStrLit(((char *)NULL), ((int64_t)0));
        bool v_ok = lin_recover_run(((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_LinTaskRecoverTramp), v_rawTask, (&(v_errMsg)));
        if ((!(v_ok))) {
            (v_tPtr)->f_panicked = true;
            (v_tPtr)->f_panicMsg = v_errMsg;
        }
        lin_fn_DeferCleanupThread();
        lin_plat_gc_lock();
        lin_g_gActiveThreads -= ((int)(((int64_t)1)));
        lin_plat_gc_unlock();
    }
}

lin_T_RtTask * lin_task_spawn_traced(lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Unit v_fn, void * v_env, size_t v_resSizeIn, int v_resKind, lin_T_RtTypeDesc * v_resDesc) {
    lin_T_RtTask * _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtTask * v_tPtr = ((lin_T_RtTask *)(lin_fn_GcAllocRaw((&(lin_g_gTaskDesc)), ((size_t)(((int64_t)sizeof(lin_T_RtTask)))))));
        void * v_resPtr = ((void *)NULL);
        if ((((int64_t)(v_resSizeIn)) > ((int64_t)0))) {
            v_resPtr = lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), v_resSizeIn);
        }
        (*(v_tPtr)) = ((lin_T_RtTask){ .f_fn = v_fn, .f_env = v_env, .f_res = v_resPtr, .f_resSize = v_resSizeIn, .f_resKind = v_resKind, .f_resDesc = v_resDesc, .f_panicked = false, .f_panicMsg = lin_fn_RtStrLit(((char *)NULL), ((int64_t)0)), .f_joined = false, .f_osThread = ((void *)NULL) });
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        lin_plat_gc_lock();
        lin_g_gActiveThreads += ((int)(((int64_t)1)));
        lin_plat_gc_unlock();
        void * v_handle = lin_plat_thread_spawn(((void *)(v_tPtr)));
        if (((v_handle) == NULL)) {
            lin_plat_gc_lock();
            lin_g_gActiveThreads -= ((int)(((int64_t)1)));
            lin_plat_gc_unlock();
            char * v_msg = ((char *)"lin runtime: thread spawn failed\n");
            lin_plat_write_stderr(v_msg, ((int64_t)(strlen(v_msg))), false);
            exit(((int)(((int64_t)1))));
        }
        (v_tPtr)->f_osThread = v_handle;
        _lin_b1 = v_tPtr;
    }
    lin_T_RtTask * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_task_join_val(lin_T_RtTask * v_tPtr, void * v_outRes) {
    if (((v_tPtr) == NULL)) {
        return;
    }
    {
        if ((!((v_tPtr)->f_joined))) {
            void * v_handle = (v_tPtr)->f_osThread;
            (v_tPtr)->f_joined = true;
            (v_tPtr)->f_osThread = ((void *)NULL);
            lin_plat_thread_join(v_handle);
        }
        lin_T_RtTask v_t = (*(v_tPtr));
        if ((v_t).f_panicked) {
            lin_panic((v_t).f_panicMsg);
        }
        if ((((!(((v_outRes) == NULL))) && (!((((v_t).f_res) == NULL)))) && (((int64_t)((v_t).f_resSize)) > ((int64_t)0)))) {
            memcpy(v_outRes, (v_t).f_res, (v_t).f_resSize);
        }
    }
}

static void lin_fn_GcMarkPtr(void * v_payload) {
    {
        if (((v_payload) == NULL)) {
            return;
        }
        lin_T_RtGcHeader * v_hdrPtr = ((((lin_T_RtGcHeader *)(v_payload))) - (((int64_t)1)));
        lin_T_RtGcHeader v_hdr = (*(v_hdrPtr));
        if (((v_hdr).f_marked != ((uint8_t)(((int64_t)0))))) {
            return;
        }
        (v_hdr).f_marked = ((uint8_t)(((int64_t)1)));
        (*(v_hdrPtr)) = v_hdr;
        if ((((v_hdr).f_desc) == NULL)) {
            return;
        }
        lin_T_RtTypeDesc v_d = (*((v_hdr).f_desc));
        if ((!((((v_d).f_trace) == NULL)))) {
            ((v_d).f_trace)(v_payload);
        }
        uint8_t * v_base = ((uint8_t *)(v_payload));
        int64_t v_i = ((int64_t)0);
        int64_t v_pcnt = ((int64_t)((v_d).f_ptrCount));
        while ((v_i < v_pcnt)) {
            int64_t v_off = ((int64_t)((((v_d).f_ptrOffsets)[v_i])));
            void * v_child = ((void *)NULL);
            memcpy(((void *)((&(v_child)))), ((void *)(((v_base) + (v_off)))), ((size_t)(((int64_t)sizeof(void *)))));
            lin_fn_GcMarkPtr(v_child);
            v_i += ((int64_t)1);
        }
    }
}

static void lin_fn_GcMarkElem(uint8_t * v_elem, int v_kind, lin_T_RtTypeDesc * v_desc) {
    {
        if ((v_kind == lin_c_ELEM_PTR)) {
            void * v_child = ((void *)NULL);
            memcpy(((void *)((&(v_child)))), ((void *)(v_elem)), ((size_t)(((int64_t)sizeof(void *)))));
            lin_fn_GcMarkPtr(v_child);
        } else {
            if ((v_kind == lin_c_ELEM_STR)) {
                lin_T_RtString v_s = ((lin_T_RtString){ .f_data = ((char *)NULL), .f_len = ((int64_t)0), .f_heap = ((uint8_t)0) });
                memcpy(((void *)((&(v_s)))), ((void *)(v_elem)), ((size_t)(((int64_t)sizeof(lin_T_RtString)))));
                lin_gc_mark_str(v_s);
            } else {
                if (((v_kind == lin_c_ELEM_STRUCT) && (!(((v_desc) == NULL))))) {
                    lin_T_RtTypeDesc v_d = (*(v_desc));
                    if ((!((((v_d).f_trace) == NULL)))) {
                        ((v_d).f_trace)(((void *)(v_elem)));
                    }
                    int64_t v_i = ((int64_t)0);
                    int64_t v_pcnt = ((int64_t)((v_d).f_ptrCount));
                    while ((v_i < v_pcnt)) {
                        int64_t v_off = ((int64_t)((((v_d).f_ptrOffsets)[v_i])));
                        void * v_child = ((void *)NULL);
                        memcpy(((void *)((&(v_child)))), ((void *)(((v_elem) + (v_off)))), ((size_t)(((int64_t)sizeof(void *)))));
                        lin_fn_GcMarkPtr(v_child);
                        v_i += ((int64_t)1);
                    }
                }
            }
        }
    }
}

static void * lin_fn_GcAllocRaw(lin_T_RtTypeDesc * v_desc, size_t v_payloadSize) {
    void * _lin_b1 = {0};
    {
        bool v_needLock = (((int64_t)(lin_g_gActiveThreads)) != ((int64_t)0));
        if (v_needLock) {
            lin_plat_gc_lock();
        }
        int64_t v_psz = ((int64_t)(v_payloadSize));
        if (((((((int64_t)(lin_g_gGcLiveBytes)) + v_psz) >= ((int64_t)(lin_g_gGcThreshold))) && (((int64_t)(lin_g_gActiveThreads)) == ((int64_t)0))) && (((int64_t)(lin_g_gGcInhibit)) == ((int64_t)0)))) {
            lin_fn_GcCollectLocked();
        }
        size_t v_total = ((size_t)((((int64_t)sizeof(lin_T_RtGcHeader)) + v_psz)));
        lin_T_RtGcHeader * v_hdrPtr = ((lin_T_RtGcHeader *)(calloc(((size_t)(((int64_t)1))), v_total)));
        if (((v_hdrPtr) == NULL)) {
            if (v_needLock) {
                lin_plat_gc_unlock();
            }
            char * v_msg = ((char *)"lin runtime: out of memory\n");
            lin_plat_write_stderr(v_msg, ((int64_t)(strlen(v_msg))), false);
            abort();
        }
        (*(v_hdrPtr)) = ((lin_T_RtGcHeader){ .f_next = lin_g_gGcHead, .f_desc = v_desc, .f_marked = ((uint8_t)(((int64_t)0))) });
        lin_g_gGcHead = v_hdrPtr;
        lin_g_gGcLiveBytes = ((size_t)((((int64_t)(lin_g_gGcLiveBytes)) + v_psz)));
        lin_g_gGcLiveCount = ((size_t)((((int64_t)(lin_g_gGcLiveCount)) + ((int64_t)1))));
        if (v_needLock) {
            lin_plat_gc_unlock();
        }
        _lin_b1 = ((void *)(((v_hdrPtr) + (((int64_t)1)))));
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

static lin_T_RtString lin_fn_RtStrLit(char * v_p, int64_t v_len) {
    lin_T_RtString _lin_ret = ((lin_T_RtString){ .f_data = v_p, .f_len = v_len, .f_heap = ((uint8_t)0) });
    return _lin_ret;
}

static void lin_fn_MapAllocBuckets(lin_T_RtMap * v_mPtr, int64_t v_cap) {
    {
        (v_mPtr)->f_cap = v_cap;
        (v_mPtr)->f_states = ((uint8_t *)(lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)(v_cap)))));
        (v_mPtr)->f_keys = ((uint8_t *)(lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)((((int64_t)((v_mPtr)->f_keySize)) * v_cap))))));
        if ((((int64_t)((v_mPtr)->f_valSize)) > ((int64_t)0))) {
            (v_mPtr)->f_vals = ((uint8_t *)(lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)((((int64_t)((v_mPtr)->f_valSize)) * v_cap))))));
        } else {
            (v_mPtr)->f_vals = ((uint8_t *)NULL);
        }
    }
}

static void lin_fn_MapRehash(lin_T_RtMap * v_mPtr, int64_t v_newCap) {
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtMap v_m = (*(v_mPtr));
        uint8_t * v_oldStates = (v_m).f_states;
        uint8_t * v_oldKeys = (v_m).f_keys;
        uint8_t * v_oldVals = (v_m).f_vals;
        int64_t v_oldCap = (v_m).f_cap;
        int64_t v_ksz = ((int64_t)((v_m).f_keySize));
        int64_t v_vsz = ((int64_t)((v_m).f_valSize));
        lin_fn_MapAllocBuckets(v_mPtr, v_newCap);
        v_m = (*(v_mPtr));
        (v_m).f_len = ((int64_t)0);
        (*(v_mPtr)) = v_m;
        int64_t v_i = ((int64_t)0);
        while ((v_i < v_oldCap)) {
            if ((((v_oldStates)[v_i]) == ((uint8_t)(((int64_t)1))))) {
                void * v_k = ((void *)(((v_oldKeys) + ((v_ksz * v_i)))));
                void * _lin_b1 = {0};
                if ((v_vsz > ((int64_t)0))) {
                    _lin_b1 = ((void *)(((v_oldVals) + ((v_vsz * v_i)))));
                } else {
                    _lin_b1 = ((void *)NULL);
                }
                void * v_v = _lin_b1;
                lin_map_set(v_mPtr, v_k, v_v);
            }
            v_i += ((int64_t)1);
        }
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
    }
}

static int64_t lin_fn_MapFind(lin_T_RtMap * v_mPtr, void * v_key) {
    int64_t _lin_b1 = {0};
    {
        lin_T_RtMap v_m = (*(v_mPtr));
        uint64_t v_mask = ((uint64_t)(((v_m).f_cap - ((int64_t)1))));
        uint64_t v_idx = (((v_m).f_hash)(v_key) & v_mask);
        int64_t v_ksz = ((int64_t)((v_m).f_keySize));
        int64_t v_step = ((int64_t)0);
        while ((v_step < (v_m).f_cap)) {
            int64_t v_slot = ((int64_t)(((v_idx + ((uint64_t)(v_step))) & v_mask)));
            uint8_t v_st = (((v_m).f_states)[v_slot]);
            if ((v_st == ((uint8_t)(((int64_t)0))))) {
                int64_t _lin_ret = (-((int64_t)1));
                return _lin_ret;
            }
            if (((v_st == ((uint8_t)(((int64_t)1)))) && ((v_m).f_eq)(((void *)((((v_m).f_keys) + ((v_ksz * v_slot))))), v_key))) {
                int64_t _lin_ret = v_slot;
                return _lin_ret;
            }
            v_step += ((int64_t)1);
        }
        _lin_b1 = (-((int64_t)1));
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

static void lin_fn_GcCollectLocked(void) {
    {
        lin_T_RtGcRootFrame * v_fPtr = lin_gc_top_frame;
        while ((!(((v_fPtr) == NULL)))) {
            lin_T_RtGcRootFrame v_f = (*(v_fPtr));
            if (((!((((v_f).f_tracedFn) == NULL))) && (!((((v_f).f_tracedAddr) == NULL))))) {
                ((v_f).f_tracedFn)((v_f).f_tracedAddr);
            }
            int64_t v_i = ((int64_t)0);
            int64_t v_cnt = ((int64_t)((v_f).f_count));
            while ((v_i < v_cnt)) {
                void * * v_slotPtr = (((v_f).f_slots)[v_i]);
                if ((!(((v_slotPtr) == NULL)))) {
                    lin_fn_GcMarkPtr((*(v_slotPtr)));
                }
                v_i += ((int64_t)1);
            }
            v_fPtr = (v_f).f_prev;
        }
        lin_fn_DeferMarkGcEntries();
        lin_T_RtGcHeader * v_prev = ((lin_T_RtGcHeader *)NULL);
        lin_T_RtGcHeader * v_cur = lin_g_gGcHead;
        int64_t v_keptBytes = ((int64_t)0);
        int64_t v_keptCount = ((int64_t)0);
        while ((!(((v_cur) == NULL)))) {
            lin_T_RtGcHeader v_hdr = (*(v_cur));
            lin_T_RtGcHeader * v_nxt = (v_hdr).f_next;
            if (((v_hdr).f_marked == ((uint8_t)(((int64_t)0))))) {
                if (((v_prev) == NULL)) {
                    lin_g_gGcHead = v_nxt;
                } else {
                    (v_prev)->f_next = v_nxt;
                }
                free(((void *)(v_cur)));
            } else {
                (v_cur)->f_marked = ((uint8_t)(((int64_t)0)));
                if ((!((((v_hdr).f_desc) == NULL)))) {
                    v_keptBytes += ((int64_t)(((v_hdr).f_desc)->f_size));
                }
                v_keptCount += ((int64_t)1);
                v_prev = v_cur;
            }
            v_cur = v_nxt;
        }
        lin_g_gGcLiveBytes = ((size_t)(v_keptBytes));
        lin_g_gGcLiveCount = ((size_t)(v_keptCount));
        int64_t v_nextThreshold = (v_keptBytes * ((int64_t)2));
        if ((v_nextThreshold < (((int64_t)512) * ((int64_t)1024)))) {
            v_nextThreshold = (((int64_t)512) * ((int64_t)1024));
        }
        lin_g_gGcThreshold = ((size_t)(v_nextThreshold));
    }
}

static void lin_fn_DeferCleanupThread(void) {
    {
        uint8_t * v_inlinePtr = ((uint8_t *)((lin_g_gDeferInline).data));
        if (((!(((lin_g_gDeferBuf) == NULL))) && (((int64_t)(uintptr_t)(lin_g_gDeferBuf)) != ((int64_t)(uintptr_t)(v_inlinePtr))))) {
            free(((void *)(lin_g_gDeferBuf)));
        }
        lin_fn_DeferResetThread();
    }
}

static void lin_fn_TestFailCstr(char * v_msg) {
    lin_test_fail(lin_fn_RtStrLit(v_msg, ((int64_t)(strlen(v_msg)))));
}

static bool lin_fn_RtStrEq(lin_T_RtString v_a, lin_T_RtString v_b) {
    if (((v_a).f_len != (v_b).f_len)) {
        bool _lin_ret = false;
        return _lin_ret;
    }
    if ((((v_a).f_len == ((int64_t)0)) || (((int64_t)(uintptr_t)((v_a).f_data)) == ((int64_t)(uintptr_t)((v_b).f_data))))) {
        bool _lin_ret = true;
        return _lin_ret;
    }
    bool _lin_b1 = {0};
    {
        if (((v_a).f_len <= ((int64_t)32))) {
            uint8_t * v_pa = ((uint8_t *)((v_a).f_data));
            uint8_t * v_pb = ((uint8_t *)((v_b).f_data));
            int64_t v_i = ((int64_t)0);
            while ((v_i < (v_a).f_len)) {
                if ((((v_pa)[v_i]) != ((v_pb)[v_i]))) {
                    bool _lin_ret = false;
                    return _lin_ret;
                }
                v_i += ((int64_t)1);
            }
            bool _lin_ret = true;
            return _lin_ret;
        }
        _lin_b1 = (memcmp(((void *)((v_a).f_data)), ((void *)((v_b).f_data)), ((size_t)((v_a).f_len))) == ((int)0));
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

static char * lin_fn_GcAllocRawBytes(int64_t v_sz) {
    char * _lin_ret = ((char *)(lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)(v_sz)))));
    return _lin_ret;
}

static lin_T_RtString lin_fn_RtStrHeap(char * v_p, int64_t v_len) {
    lin_T_RtString _lin_ret = ((lin_T_RtString){ .f_data = v_p, .f_len = v_len, .f_heap = ((uint8_t)1) });
    return _lin_ret;
}

static void lin_fn_UnixInitGcMutex(void) {
    {
        pthread_mutex_init(((void *)(((uint64_t *)((lin_g_gUnixGcMutex).data)))), ((void *)NULL));
    }
}

static void lin_fn_UnixWriteFdRaw(int v_fd, char * v_data, int64_t v_len, bool v_nl) {
    {
        fflush(((void *)NULL));
        if (((!(((v_data) == NULL))) && (v_len > ((int64_t)0)))) {
            int64_t v_off = ((int64_t)0);
            while ((v_off < v_len)) {
                int64_t v_n = write(v_fd, ((void *)(((v_data) + (v_off)))), ((size_t)((v_len - v_off))));
                if ((v_n <= ((int64_t)0))) {
                    break;
                }
                v_off += v_n;
            }
        }
        if (v_nl) {
            uint8_t v_nlByte = ((uint8_t)(((int64_t)10)));
            write(v_fd, ((void *)((&(v_nlByte)))), ((size_t)(((int64_t)1))));
        }
    }
}

static bool lin_fn_PlatReadStdinByte(uint8_t * v_outByte) {
    bool _lin_b1 = {0};
    {
        int64_t v_got = read(((int)(((int64_t)0))), ((void *)(v_outByte)), ((size_t)(((int64_t)1))));
        _lin_b1 = (v_got == ((int64_t)1));
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

static int64_t lin_fn_PlatReadStdinExact(uint8_t * v_buf, int64_t v_n) {
    int64_t _lin_b1 = {0};
    {
        int64_t v_off = ((int64_t)0);
        while ((v_off < v_n)) {
            int64_t v_got = read(((int)(((int64_t)0))), ((void *)(((v_buf) + (v_off)))), ((size_t)((v_n - v_off))));
            if ((v_got <= ((int64_t)0))) {
                break;
            }
            v_off += v_got;
        }
        _lin_b1 = v_off;
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

static void lin_fn_PlatInitConsoleUtf8(void) {
}

static void lin_fn_ListPushRtString(lin_T_RtList * v_lPtr, lin_T_RtString v_s) {
    {
        lin_T_RtList v_l = (*(v_lPtr));
        lin_list_ensure(v_lPtr, ((v_l).f_len + ((int64_t)1)));
        v_l = (*(v_lPtr));
        lin_T_RtString * v_slot = ((((lin_T_RtString *)((v_l).f_data))) + ((v_l).f_len));
        (*(v_slot)) = v_s;
        (v_l).f_len += ((int64_t)1);
        (*(v_lPtr)) = v_l;
    }
}

static int64_t lin_fn_UnixDirentNameOff(void) {
    int64_t _lin_ret = ((int64_t)21);
    return _lin_ret;
}

static bool lin_fn_IsDotOrDotDot(char * v_name) {
    bool _lin_b1 = {0};
    {
        uint8_t v_c0 = ((uint8_t)(((v_name)[((int64_t)0)])));
        if ((v_c0 != ((uint8_t)46u))) {
            bool _lin_ret = false;
            return _lin_ret;
        }
        uint8_t v_c1 = ((uint8_t)(((v_name)[((int64_t)1)])));
        if ((v_c1 == ((uint8_t)(((int64_t)0))))) {
            bool _lin_ret = true;
            return _lin_ret;
        }
        _lin_b1 = ((v_c1 == ((uint8_t)46u)) && (((uint8_t)(((v_name)[((int64_t)2)]))) == ((uint8_t)(((int64_t)0)))));
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

static void lin_fn_PlatSortRtStrings(lin_T_RtString * v_arr, int64_t v_count) {
    if ((v_count <= ((int64_t)1))) {
        return;
    }
    {
        int64_t v_gap = ((v_count) / (((int64_t)2)));
        while ((v_gap > ((int64_t)0))) {
            int64_t v_i = v_gap;
            while ((v_i < v_count)) {
                lin_T_RtString v_tmp = (*(((v_arr) + (v_i))));
                int64_t v_j = v_i;
                while (((v_j >= v_gap) && (lin_fn_PlatCmpRtStr((*(((v_arr) + ((v_j - v_gap))))), v_tmp) > ((int)(((int64_t)0)))))) {
                    (*(((v_arr) + (v_j)))) = (*(((v_arr) + ((v_j - v_gap)))));
                    v_j -= v_gap;
                }
                (*(((v_arr) + (v_j)))) = v_tmp;
                v_i += ((int64_t)1);
            }
            v_gap /= ((int64_t)2);
        }
    }
}

static void lin_fn_PlatMkdirSingle(char * v_path) {
    {
        mkdir(v_path, ((uint32_t)(((int64_t)0x1ED))));
    }
}

static void * lin_fn_UnixThreadEntry(void * v_arg) {
    lin_rt_task_run_and_cleanup(v_arg);
    void * _lin_ret = ((void *)NULL);
    return _lin_ret;
}

static void lin_fn_SbGrow(lin_T_RtStringBuilder * v_sbPtr, int64_t v_extra) {
    {
        lin_T_RtStringBuilder v_sb = (*(v_sbPtr));
        if (((((v_sb).f_len + v_extra) + ((int64_t)1)) <= (v_sb).f_cap)) {
            return;
        }
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        int64_t v_ncap = ((v_sb).f_cap * ((int64_t)2));
        while ((v_ncap < (((v_sb).f_len + v_extra) + ((int64_t)1)))) {
            v_ncap *= ((int64_t)2);
        }
        char * v_nbuf = lin_fn_GcAllocRawBytes(v_ncap);
        if (((v_sb).f_len > ((int64_t)0))) {
            memcpy(((void *)(v_nbuf)), ((void *)((v_sb).f_data)), ((size_t)((v_sb).f_len)));
        }
        (v_sb).f_data = v_nbuf;
        (v_sb).f_cap = v_ncap;
        (*(v_sbPtr)) = v_sb;
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
    }
}

static void lin_fn_SbAppendCstrLen(lin_T_RtStringBuilder * v_sbPtr, char * v_p, int64_t v_len) {
    if ((v_len <= ((int64_t)0))) {
        return;
    }
    {
        lin_fn_SbGrow(v_sbPtr, v_len);
        lin_T_RtStringBuilder v_sb = (*(v_sbPtr));
        memcpy(((void *)((((v_sb).f_data) + ((v_sb).f_len)))), ((void *)(v_p)), ((size_t)(v_len)));
        (v_sb).f_len += v_len;
        (*(v_sbPtr)) = v_sb;
    }
}

static void lin_fn_NotifyChanWaiters(lin_T_RtChannel * v_chPtr) {
    {
        lin_T_RtChanWaitNode * v_w = (v_chPtr)->f_waiters;
        while ((!(((v_w) == NULL)))) {
            lin_T_RtSelectSignal * v_sig = (v_w)->f_sig;
            if ((!(((v_sig) == NULL)))) {
                lin_plat_mutex_lock((v_sig)->f_lock);
                (v_sig)->f_notified = true;
                lin_plat_cond_signal((v_sig)->f_cond);
                lin_plat_mutex_unlock((v_sig)->f_lock);
            }
            v_w = (v_w)->f_next;
        }
    }
}

static lin_T_RtSelectSignal * lin_fn_EnsureSelectSignal(void) {
    lin_T_RtSelectSignal * _lin_b1 = {0};
    {
        lin_T_RtSelectSignal * v_sig = (&(lin_g_gSelectSignal));
        if ((!((v_sig)->f_inited))) {
            (v_sig)->f_lock = lin_plat_mutex_create();
            (v_sig)->f_cond = lin_plat_cond_create();
            (v_sig)->f_notified = false;
            (v_sig)->f_inited = true;
        }
        _lin_b1 = v_sig;
    }
    lin_T_RtSelectSignal * _lin_ret = _lin_b1;
    return _lin_ret;
}

static int64_t lin_fn_SelectRunWithBufs(lin_T_RtSelectCase * v_casesPtr, int64_t v_count, bool v_hasDefault, bool * v_outOk, lin_T_RtChannel * * v_uniqChans, lin_T_RtChanWaitNode * v_waitNodes) {
    int64_t _lin_b1 = {0};
    {
        int64_t v_uniqCount = ((int64_t)0);
        int64_t v_ci = ((int64_t)0);
        while ((v_ci < v_count)) {
            lin_T_RtSelectCase v_c = ((v_casesPtr)[v_ci]);
            if ((((v_c).f_kind != ((int)(((int64_t)0)))) && (!((((v_c).f_ch) == NULL))))) {
                bool v_seen = false;
                int64_t v_ui = ((int64_t)0);
                while ((v_ui < v_uniqCount)) {
                    if ((((int64_t)(uintptr_t)(((v_uniqChans)[v_ui]))) == ((int64_t)(uintptr_t)((v_c).f_ch)))) {
                        v_seen = true;
                        break;
                    }
                    v_ui += ((int64_t)1);
                }
                if ((!(v_seen))) {
                    ((v_uniqChans)[v_uniqCount]) = (v_c).f_ch;
                    v_uniqCount += ((int64_t)1);
                }
            }
            v_ci += ((int64_t)1);
        }
        if ((v_uniqCount == ((int64_t)0))) {
            if ((!(((v_outOk) == NULL)))) {
                (*(v_outOk)) = false;
            }
            if (v_hasDefault) {
                int64_t _lin_ret = (-((int64_t)1));
                return _lin_ret;
            }
            lin_T_RtSelectSignal * v_sig = lin_fn_EnsureSelectSignal();
            lin_plat_mutex_lock((v_sig)->f_lock);
            (v_sig)->f_notified = false;
            while ((!((v_sig)->f_notified))) {
                lin_plat_cond_wait((v_sig)->f_cond, (v_sig)->f_lock);
            }
            lin_plat_mutex_unlock((v_sig)->f_lock);
            int64_t _lin_ret = (-((int64_t)1));
            return _lin_ret;
        }
        int64_t v_si = ((int64_t)1);
        while ((v_si < v_uniqCount)) {
            lin_T_RtChannel * v_key = ((v_uniqChans)[v_si]);
            int64_t v_sj = (v_si - ((int64_t)1));
            while (((v_sj >= ((int64_t)0)) && (((int64_t)(uintptr_t)(((v_uniqChans)[v_sj]))) > ((int64_t)(uintptr_t)(v_key))))) {
                ((v_uniqChans)[(v_sj + ((int64_t)1))]) = ((v_uniqChans)[v_sj]);
                v_sj -= ((int64_t)1);
            }
            ((v_uniqChans)[(v_sj + ((int64_t)1))]) = v_key;
            v_si += ((int64_t)1);
        }
        lin_g_gSelectRng = ((lin_g_gSelectRng * ((uint64_t)6364136223846793005ULL)) + ((uint64_t)1442695040888963407ULL));
        int64_t v_startOff = ((((int64_t)(((lin_g_gSelectRng >> ((int64_t)16)) & ((uint64_t)0x7FFFFFFFFFFFFFFFULL))))) % (v_count));
        lin_T_RtSelectSignal * v_sig = lin_fn_EnsureSelectSignal();
        while (true) {
            int64_t v_li = ((int64_t)0);
            while ((v_li < v_uniqCount)) {
                lin_plat_chan_lock((((v_uniqChans)[v_li]))->f_osSync);
                v_li += ((int64_t)1);
            }
            int64_t v_k = ((int64_t)0);
            while ((v_k < v_count)) {
                int64_t v_idx = (((v_startOff + v_k)) % (v_count));
                lin_T_RtSelectCase v_c = ((v_casesPtr)[v_idx]);
                if ((((v_c).f_kind == ((int)(((int64_t)1)))) && (!((((v_c).f_ch) == NULL))))) {
                    lin_T_RtChannel v_ch = (*((v_c).f_ch));
                    if (((v_ch).f_count > ((int64_t)0))) {
                        int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
                        if (((!((((v_c).f_valPtr) == NULL))) && (v_esz > ((int64_t)0)))) {
                            memcpy((v_c).f_valPtr, ((void *)((((v_ch).f_buf) + ((v_esz * (v_ch).f_head))))), (v_ch).f_elemSize);
                        }
                        (v_ch).f_head = ((((v_ch).f_head + ((int64_t)1))) % ((v_ch).f_cap));
                        (v_ch).f_count -= ((int64_t)1);
                        (*((v_c).f_ch)) = v_ch;
                        lin_plat_chan_signal_not_full((v_ch).f_osSync);
                        lin_fn_NotifyChanWaiters((v_c).f_ch);
                        lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
                        if ((!(((v_outOk) == NULL)))) {
                            (*(v_outOk)) = true;
                        }
                        int64_t _lin_ret = v_idx;
                        return _lin_ret;
                    } else {
                        if ((v_ch).f_closed) {
                            if (((!((((v_c).f_valPtr) == NULL))) && (((int64_t)((v_ch).f_elemSize)) > ((int64_t)0)))) {
                                memset((v_c).f_valPtr, ((int)(((int64_t)0))), (v_ch).f_elemSize);
                            }
                            lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
                            if ((!(((v_outOk) == NULL)))) {
                                (*(v_outOk)) = false;
                            }
                            int64_t _lin_ret = v_idx;
                            return _lin_ret;
                        }
                    }
                } else {
                    if ((((v_c).f_kind == ((int)(((int64_t)2)))) && (!((((v_c).f_ch) == NULL))))) {
                        lin_T_RtChannel v_ch = (*((v_c).f_ch));
                        if ((v_ch).f_closed) {
                            lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
                            if ((!(((v_outOk) == NULL)))) {
                                (*(v_outOk)) = false;
                            }
                            int64_t _lin_ret = v_idx;
                            return _lin_ret;
                        } else {
                            if (((v_ch).f_count < (v_ch).f_cap)) {
                                int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
                                int64_t v_tail = ((((v_ch).f_head + (v_ch).f_count)) % ((v_ch).f_cap));
                                if (((!((((v_c).f_valPtr) == NULL))) && (v_esz > ((int64_t)0)))) {
                                    memcpy(((void *)((((v_ch).f_buf) + ((v_esz * v_tail))))), (v_c).f_valPtr, (v_ch).f_elemSize);
                                }
                                (v_ch).f_count += ((int64_t)1);
                                (*((v_c).f_ch)) = v_ch;
                                lin_plat_chan_signal_not_empty((v_ch).f_osSync);
                                lin_fn_NotifyChanWaiters((v_c).f_ch);
                                lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
                                if ((!(((v_outOk) == NULL)))) {
                                    (*(v_outOk)) = true;
                                }
                                int64_t _lin_ret = v_idx;
                                return _lin_ret;
                            }
                        }
                    }
                }
                v_k += ((int64_t)1);
            }
            if (v_hasDefault) {
                lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
                if ((!(((v_outOk) == NULL)))) {
                    (*(v_outOk)) = false;
                }
                int64_t _lin_ret = (-((int64_t)1));
                return _lin_ret;
            }
            lin_plat_mutex_lock((v_sig)->f_lock);
            (v_sig)->f_notified = false;
            lin_plat_mutex_unlock((v_sig)->f_lock);
            int64_t v_wi = ((int64_t)0);
            while ((v_wi < v_uniqCount)) {
                ((v_waitNodes)[v_wi]) = ((lin_T_RtChanWaitNode){ .f_sig = v_sig, .f_next = (((v_uniqChans)[v_wi]))->f_waiters });
                (((v_uniqChans)[v_wi]))->f_waiters = (&(((v_waitNodes)[v_wi])));
                v_wi += ((int64_t)1);
            }
            lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
            lin_plat_mutex_lock((v_sig)->f_lock);
            while ((!((v_sig)->f_notified))) {
                lin_plat_cond_wait((v_sig)->f_cond, (v_sig)->f_lock);
            }
            lin_plat_mutex_unlock((v_sig)->f_lock);
            int64_t v_ri = ((int64_t)0);
            while ((v_ri < v_uniqCount)) {
                lin_plat_chan_lock((((v_uniqChans)[v_ri]))->f_osSync);
                lin_T_RtChanWaitNode * v_prev = ((lin_T_RtChanWaitNode *)NULL);
                lin_T_RtChanWaitNode * v_cur = (((v_uniqChans)[v_ri]))->f_waiters;
                lin_T_RtChanWaitNode * v_target = (&(((v_waitNodes)[v_ri])));
                while ((!(((v_cur) == NULL)))) {
                    if ((((int64_t)(uintptr_t)(v_cur)) == ((int64_t)(uintptr_t)(v_target)))) {
                        if (((v_prev) == NULL)) {
                            (((v_uniqChans)[v_ri]))->f_waiters = (v_cur)->f_next;
                        } else {
                            (v_prev)->f_next = (v_cur)->f_next;
                        }
                        break;
                    }
                    v_prev = v_cur;
                    v_cur = (v_cur)->f_next;
                }
                v_ri += ((int64_t)1);
            }
            lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
        }
        _lin_b1 = (-((int64_t)1));
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

static void lin_fn_DeferResetThread(void) {
    {
        lin_g_gDeferBuf = ((uint8_t *)NULL);
        lin_g_gDeferCap = ((size_t)(((int64_t)0)));
        lin_g_gDeferUsed = ((size_t)(((int64_t)0)));
        lin_g_gDeferTopOff = ((size_t)(((int64_t)0)));
    }
}

static void lin_fn_LinTaskRecoverTramp(void * v_rawTask) {
    {
        lin_T_RtTask v_t = (*(((lin_T_RtTask *)(v_rawTask))));
        ((v_t).f_fn)((v_t).f_env, (v_t).f_res);
    }
}

static void lin_fn_DeferMarkGcEntries(void) {
    {
        if (((lin_g_gDeferBuf) == NULL)) {
            return;
        }
        int64_t v_off = ((int64_t)(lin_g_gDeferTopOff));
        while ((v_off != ((int64_t)0))) {
            lin_T_RtDeferEntry v_de = (*(((lin_T_RtDeferEntry *)(((lin_g_gDeferBuf) + (v_off))))));
            if (((!((((v_de).f_trace) == NULL))) && (((int64_t)((v_de).f_envSize)) > ((int64_t)0)))) {
                ((v_de).f_trace)(((void *)(((((lin_g_gDeferBuf) + (v_off))) + (((int64_t)sizeof(lin_T_RtDeferEntry)))))));
            }
            v_off = ((int64_t)((v_de).f_prevTopOff));
        }
    }
}

static int lin_fn_PlatCmpRtStr(lin_T_RtString v_a, lin_T_RtString v_b) {
    int _lin_b1 = {0};
    {
        int64_t _lin_b2 = {0};
        if (((v_a).f_len < (v_b).f_len)) {
            _lin_b2 = (v_a).f_len;
        } else {
            _lin_b2 = (v_b).f_len;
        }
        int64_t v_minLen = _lin_b2;
        if ((((v_minLen > ((int64_t)0)) && (!((((v_a).f_data) == NULL)))) && (!((((v_b).f_data) == NULL))))) {
            int v_cmp = memcmp(((void *)((v_a).f_data)), ((void *)((v_b).f_data)), ((size_t)(v_minLen)));
            if ((v_cmp != ((int)(((int64_t)0))))) {
                int _lin_ret = v_cmp;
                return _lin_ret;
            }
        }
        if (((v_a).f_len < (v_b).f_len)) {
            int _lin_ret = ((int)((-(((int64_t)1)))));
            return _lin_ret;
        }
        if (((v_a).f_len > (v_b).f_len)) {
            int _lin_ret = ((int)(((int64_t)1)));
            return _lin_ret;
        }
        _lin_b1 = ((int)(((int64_t)0)));
    }
    int _lin_ret = _lin_b1;
    return _lin_ret;
}

static void lin_fn_SelectUnlockAll(lin_T_RtChannel * * v_uniqChans, int64_t v_uniqCount) {
    {
        int64_t v_i = (v_uniqCount - ((int64_t)1));
        while ((v_i >= ((int64_t)0))) {
            lin_plat_chan_unlock((((v_uniqChans)[v_i]))->f_osSync);
            v_i -= ((int64_t)1);
        }
    }
}

#else
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

typedef struct lin_T_RtUnixChanSync lin_T_RtUnixChanSync;
typedef struct lin_T_RtTypeDesc lin_T_RtTypeDesc;
typedef struct lin_T_RtGcRootFrame lin_T_RtGcRootFrame;
typedef struct lin_T_RtGcHeader lin_T_RtGcHeader;
typedef struct lin_T_RtDeferEntry lin_T_RtDeferEntry;
typedef struct lin_T_RtString lin_T_RtString;
typedef struct lin_T_RtStringBuilder lin_T_RtStringBuilder;
typedef struct lin_T_RtList lin_T_RtList;
typedef struct lin_T_RtSlice lin_T_RtSlice;
typedef struct lin_T_RtMap lin_T_RtMap;
typedef struct lin_T_RtMutex lin_T_RtMutex;
typedef struct lin_T_RtSelectSignal lin_T_RtSelectSignal;
typedef struct lin_T_RtChanWaitNode lin_T_RtChanWaitNode;
typedef struct lin_T_RtSelectCase lin_T_RtSelectCase;
typedef struct lin_T_RtChannel lin_T_RtChannel;
typedef struct lin_T_RtTask lin_T_RtTask;
typedef struct lin_E_AttrTarget lin_E_AttrTarget;
typedef struct lin_E_TargetOS lin_E_TargetOS;
typedef struct lin_E_TargetArch lin_E_TargetArch;
typedef struct lin_E_BuildMode lin_E_BuildMode;
typedef struct lin_E_Ordering lin_E_Ordering;
typedef struct lin_E_ChanSendError lin_E_ChanSendError;
typedef struct lin_E_TrySend lin_E_TrySend;
typedef void (*lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)(void *);
typedef uint64_t (*lin_CF_CFunc_Fn_RawPtr__CVoid__U64)(void *);
typedef bool (*lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool)(void *, void *);
typedef void (*lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Unit)(void *, void *);
typedef void (*lin_CF_CFunc_Fn__Unit)(void);
typedef void * (*lin_CF_CFunc_Fn_RawPtr__CVoid__RawPtr__CVoid)(void *);

typedef struct { uint64_t data[8]; } lin_Arr_U64_8;
typedef struct { uint8_t data[4096]; } lin_Arr_U8_4096;
typedef struct { uint64_t data[4]; } lin_Arr_U64_4;
typedef struct { char data[128]; } lin_Arr_CChar_128;
typedef struct { char data[512]; } lin_Arr_CChar_512;
typedef struct { int64_t data[2]; } lin_Arr_I64_2;
typedef struct { char data[32]; } lin_Arr_CChar_32;
typedef struct { char data[64]; } lin_Arr_CChar_64;
typedef struct { char data[4]; } lin_Arr_CChar_4;
typedef struct { lin_T_RtChannel * data[64]; } lin_Arr_RawPtr__RtChannel_64;
struct lin_T_RtUnixChanSync {
    lin_Arr_U64_8 f_mu;
    lin_Arr_U64_8 f_notEmpty;
    lin_Arr_U64_8 f_notFull;
};
struct lin_T_RtTypeDesc {
    char * f_name;
    size_t f_size;
    size_t f_ptrCount;
    size_t * f_ptrOffsets;
    lin_CF_CFunc_Fn_RawPtr__CVoid__Unit f_trace;
};
struct lin_T_RtGcRootFrame {
    lin_T_RtGcRootFrame * f_prev;
    size_t f_count;
    void * * * f_slots;
    void * f_tracedAddr;
    lin_CF_CFunc_Fn_RawPtr__CVoid__Unit f_tracedFn;
};
struct lin_T_RtGcHeader {
    lin_T_RtGcHeader * f_next;
    lin_T_RtTypeDesc * f_desc;
    uint8_t f_marked;
};
struct lin_T_RtDeferEntry {
    lin_CF_CFunc_Fn_RawPtr__CVoid__Unit f_fn;
    lin_CF_CFunc_Fn_RawPtr__CVoid__Unit f_trace;
    size_t f_prevTopOff;
    size_t f_prevUsed;
    size_t f_envSize;
    size_t f_pad;
};
struct lin_T_RtString {
    char * f_data;
    int64_t f_len;
    uint8_t f_heap;
};
struct lin_T_RtStringBuilder {
    char * f_data;
    int64_t f_len;
    int64_t f_cap;
};
struct lin_T_RtList {
    void * f_data;
    int64_t f_len;
    int64_t f_cap;
    size_t f_elemSize;
    int f_elemKind;
    lin_T_RtTypeDesc * f_elemDesc;
};
struct lin_T_RtSlice {
    void * f_data;
    int64_t f_len;
};
struct lin_T_RtMap {
    uint8_t * f_states;
    uint8_t * f_keys;
    uint8_t * f_vals;
    int64_t f_len;
    int64_t f_cap;
    size_t f_keySize;
    size_t f_valSize;
    lin_CF_CFunc_Fn_RawPtr__CVoid__U64 f_hash;
    lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool f_eq;
    int f_keyKind;
    lin_T_RtTypeDesc * f_keyDesc;
    int f_valKind;
    lin_T_RtTypeDesc * f_valDesc;
};
struct lin_T_RtMutex {
    void * f_val;
    size_t f_valSize;
    int f_valKind;
    lin_T_RtTypeDesc * f_valDesc;
    void * f_osLock;
};
struct lin_T_RtSelectSignal {
    void * f_lock;
    void * f_cond;
    bool f_notified;
    bool f_inited;
};
struct lin_T_RtChanWaitNode {
    lin_T_RtSelectSignal * f_sig;
    lin_T_RtChanWaitNode * f_next;
};
struct lin_T_RtSelectCase {
    lin_T_RtChannel * f_ch;
    int f_kind;
    void * f_valPtr;
};
struct lin_T_RtChannel {
    uint8_t * f_buf;
    int64_t f_cap;
    int64_t f_head;
    int64_t f_count;
    size_t f_elemSize;
    int f_elemKind;
    lin_T_RtTypeDesc * f_elemDesc;
    bool f_closed;
    void * f_osSync;
    lin_T_RtChanWaitNode * f_waiters;
};
struct lin_T_RtTask {
    lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Unit f_fn;
    void * f_env;
    void * f_res;
    size_t f_resSize;
    int f_resKind;
    lin_T_RtTypeDesc * f_resDesc;
    bool f_panicked;
    lin_T_RtString f_panicMsg;
    bool f_joined;
    void * f_osThread;
};
struct lin_E_AttrTarget {
    int32_t tag;
};
struct lin_E_TargetOS {
    int32_t tag;
};
struct lin_E_TargetArch {
    int32_t tag;
};
struct lin_E_BuildMode {
    int32_t tag;
};
struct lin_E_Ordering {
    int32_t tag;
};
struct lin_E_ChanSendError {
    int32_t tag;
};
struct lin_E_TrySend {
    int32_t tag;
};

typedef struct { lin_T_RtChanWaitNode data[64]; } lin_Arr_RtChanWaitNode_64;
lin_T_RtList * lin_list_new_traced(size_t v_elemSizeIn, int64_t v_initCapIn, int v_kind, lin_T_RtTypeDesc * v_elemDesc);
lin_T_RtList * lin_list_new(size_t v_elemSize, int64_t v_initCap);
void lin_list_ensure(lin_T_RtList * v_lPtr, int64_t v_need);
void lin_list_check_bounds(int64_t v_idx, int64_t v_len);
lin_T_RtSlice lin_list_slice(lin_T_RtList * v_lPtr, int64_t v_startIn, int64_t v_endIn);
lin_T_RtSlice lin_slice_sub(lin_T_RtSlice v_s, int64_t v_startIn, int64_t v_endIn, size_t v_elemSize);
uint64_t lin_hash_i64(void * v_key);
bool lin_eq_i64_ptr(void * v_a, void * v_b);
uint64_t lin_hash_str(void * v_key);
bool lin_eq_str_ptr(void * v_a, void * v_b);
static void lin_fn_MapAllocBuckets(lin_T_RtMap * v_mPtr, int64_t v_cap);
lin_T_RtMap * lin_map_new_traced2(size_t v_keySizeIn, size_t v_valSize, lin_CF_CFunc_Fn_RawPtr__CVoid__U64 v_hashFn, lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool v_eqFn, int v_keyKind, lin_T_RtTypeDesc * v_keyDesc, int v_valKind, lin_T_RtTypeDesc * v_valDesc);
lin_T_RtMap * lin_map_new_traced(size_t v_keySizeIn, size_t v_valSize, lin_CF_CFunc_Fn_RawPtr__CVoid__U64 v_hashFn, lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool v_eqFn, int v_keyKind, int v_valKind, lin_T_RtTypeDesc * v_valDesc);
lin_T_RtMap * lin_map_new(size_t v_keySize, size_t v_valSize, lin_CF_CFunc_Fn_RawPtr__CVoid__U64 v_hashFn, lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool v_eqFn);
static void lin_fn_MapRehash(lin_T_RtMap * v_mPtr, int64_t v_newCap);
void lin_map_set(lin_T_RtMap * v_mPtr, void * v_key, void * v_val);
static int64_t lin_fn_MapFind(lin_T_RtMap * v_mPtr, void * v_key);
bool lin_map_get(lin_T_RtMap * v_mPtr, void * v_key, void * v_outVal);
bool lin_map_has(lin_T_RtMap * v_mPtr, void * v_key);
bool lin_map_delete(lin_T_RtMap * v_mPtr, void * v_key);
int64_t lin_map_len(lin_T_RtMap * v_mPtr);
int64_t lin_map_cap(lin_T_RtMap * v_mPtr);
bool lin_map_entry_at(lin_T_RtMap * v_mPtr, int64_t v_idx, void * v_outKey, void * v_outVal);
size_t lin_defer_mark(void);
void lin_defer_push(lin_CF_CFunc_Fn_RawPtr__CVoid__Unit v_fn, lin_CF_CFunc_Fn_RawPtr__CVoid__Unit v_trace, void * v_env, size_t v_envSize);
void lin_defer_run_until(size_t v_mark);
static void lin_fn_DeferMarkGcEntries(void);
size_t lin_rt_defer_used(void);
void lin_rt_defer_restore(size_t v_topOff, size_t v_used);
static void lin_fn_DeferResetThread(void);
static void lin_fn_DeferCleanupThread(void);
static void lin_fn_TraceStringBuilder(void * v_raw);
static void lin_fn_TraceList(void * v_raw);
static void lin_fn_TraceMap(void * v_raw);
static void lin_fn_TraceChannel(void * v_raw);
static void lin_fn_TraceMutex(void * v_raw);
static void lin_fn_TraceTask(void * v_raw);
static void lin_fn_GcMarkElem(uint8_t * v_elem, int v_kind, lin_T_RtTypeDesc * v_desc);
static void lin_fn_GcMarkPtr(void * v_payload);
void lin_gc_mark(void * v_payload);
void lin_gc_mark_str(lin_T_RtString v_s);
void lin_gc_trace_str(void * v_raw);
static void lin_fn_GcCollectLocked(void);
void lin_gc_collect(void);
static void * lin_fn_GcAllocRaw(lin_T_RtTypeDesc * v_desc, size_t v_payloadSize);
void * lin_gc_alloc(lin_T_RtTypeDesc * v_desc);
void lin_gc_shutdown(void);
size_t lin_gc_live_objects(void);
int lin_rt_gc_inhibit_get(void);
void lin_rt_gc_inhibit_set(int v_v);
void * lin_rt_gc_alloc_bytes(size_t v_sz);
_Noreturn void lin_os_exit(int64_t v_code);
_Noreturn void lin_panic(lin_T_RtString v_msg);
static void lin_fn_TestFailCstr(char * v_msg);
void lin_assert(bool v_cond, lin_T_RtString v_msg);
void lin_assert_eq_i64(int64_t v_actual, int64_t v_expected);
void lin_assert_eq_f64(double v_actual, double v_expected);
void lin_assert_eq_bool(bool v_actual, bool v_expected);
void lin_assert_eq_str(lin_T_RtString v_actual, lin_T_RtString v_expected);
void lin_assert_ne_i64(int64_t v_actual, int64_t v_expected);
void lin_assert_ne_f64(double v_actual, double v_expected);
void lin_assert_ne_bool(bool v_actual, bool v_expected);
void lin_assert_ne_str(lin_T_RtString v_actual, lin_T_RtString v_expected);
lin_T_RtString lin_test_temp_dir(lin_T_RtString v_testName);
void lin_bench_keep(void * v_p);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int64_t write(int, void *, size_t);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int64_t read(int, void *, size_t);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int clock_gettime(int, int64_t *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int mkdir(char *, uint32_t);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern void * opendir(char *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern void * readdir(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int closedir(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_mutex_init(void *, void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_mutex_lock(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_mutex_unlock(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_cond_init(void *, void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_cond_wait(void *, void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_cond_signal(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_cond_broadcast(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_once(void *, lin_CF_CFunc_Fn__Unit);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_create(void * *, void *, lin_CF_CFunc_Fn_RawPtr__CVoid__RawPtr__CVoid, void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_join(void *, void * *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
static void lin_fn_UnixInitGcMutex(void);
void lin_plat_gc_lock(void);
void lin_plat_gc_unlock(void);
static void lin_fn_UnixWriteFdRaw(int v_fd, char * v_data, int64_t v_len, bool v_nl);
void lin_plat_write_stdout(char * v_data, int64_t v_len, bool v_nl);
void lin_plat_write_stderr(char * v_data, int64_t v_len, bool v_nl);
void lin_plat_write_panic(char * v_data, int64_t v_len);
void lin_plat_flush_stdout(void);
void lin_os_write_stdout(lin_T_RtString v_s);
static bool lin_fn_PlatReadStdinByte(uint8_t * v_outByte);
lin_T_RtString lin_os_read_stdin_line(void);
static int64_t lin_fn_PlatReadStdinExact(uint8_t * v_buf, int64_t v_n);
lin_T_RtString lin_os_read_stdin_bytes(int64_t v_n);
static void lin_fn_PlatInitConsoleUtf8(void);
void lin_set_args(int v_argc, char * * v_argv);
static void lin_fn_ListPushRtString(lin_T_RtList * v_lPtr, lin_T_RtString v_s);
lin_T_RtList * lin_os_args(void);
lin_T_RtString lin_os_env(lin_T_RtString v_name);
lin_T_RtString lin_os_read_file(lin_T_RtString v_path);
bool lin_os_write_file(lin_T_RtString v_path, lin_T_RtString v_content);
void * lin_fs_open(lin_T_RtString v_path, lin_T_RtString v_mode);
int64_t lin_fs_write(void * v_fp, lin_T_RtString v_content);
lin_T_RtString lin_fs_read_chunk(void * v_fp, int64_t v_cap);
void lin_fs_close(void * v_fp);
bool lin_os_is_dir(lin_T_RtString v_path);
static bool lin_fn_IsDotOrDotDot(char * v_name);
static int lin_fn_PlatCmpRtStr(lin_T_RtString v_a, lin_T_RtString v_b);
static void lin_fn_PlatSortRtStrings(lin_T_RtString * v_arr, int64_t v_count);
static int64_t lin_fn_UnixDirentNameOff(void);
lin_T_RtList * lin_os_list_dir(lin_T_RtString v_dir);
static void lin_fn_PlatMkdirSingle(char * v_path);
bool lin_os_mkdir_all(lin_T_RtString v_dir);
bool lin_os_remove(lin_T_RtString v_path);
int64_t lin_os_now_nanos(void);
int64_t lin_os_run_cmd(lin_T_RtString v_cmd);
lin_T_RtString lin_os_host_os(void);
lin_T_RtString lin_os_host_arch(void);
void lin_bench_run(char * v_name, lin_CF_CFunc_Fn__Unit v_fn);
void lin_bench_iter(lin_T_RtString v_name, int64_t v_bytesPerOp, lin_CF_CFunc_Fn_RawPtr__CVoid__Unit v_fn, void * v_env);
void * lin_plat_mutex_create(void);
void lin_plat_mutex_lock(void * v_m);
void lin_plat_mutex_unlock(void * v_m);
void * lin_plat_chan_create(void);
void lin_plat_chan_lock(void * v_s);
void lin_plat_chan_unlock(void * v_s);
void lin_plat_chan_wait_not_empty(void * v_s);
void lin_plat_chan_wait_not_full(void * v_s);
void lin_plat_chan_signal_not_empty(void * v_s);
void lin_plat_chan_signal_not_full(void * v_s);
void lin_plat_chan_broadcast_all(void * v_s);
void * lin_plat_cond_create(void);
void lin_plat_cond_wait(void * v_c, void * v_lock);
void lin_plat_cond_signal(void * v_c);
static void * lin_fn_UnixThreadEntry(void * v_arg);
void * lin_plat_thread_spawn(void * v_taskPtr);
void lin_plat_thread_join(void * v_handle);
static char * lin_fn_GcAllocRawBytes(int64_t v_sz);
lin_T_RtString lin_str_concat(lin_T_RtString v_a, lin_T_RtString v_b);
uint8_t lin_str_byte_at(lin_T_RtString v_s, int64_t v_idx);
lin_T_RtString lin_str_slice(lin_T_RtString v_s, int64_t v_startIn, int64_t v_endIn);
bool lin_str_contains(lin_T_RtString v_s, lin_T_RtString v_sub);
lin_T_RtString lin_i64_to_str(int64_t v_n);
void * lin_raw_alloc(int64_t v_bytes);
void lin_raw_free(void * v_ptr);
uint8_t * lin_str_as_raw_ptr(lin_T_RtString v_s);
uint8_t * lin_str_to_cstr(lin_T_RtString v_s);
lin_T_RtString lin_str_from_cstr(uint8_t * v_p);
lin_T_RtString lin_str_from_bytes(uint8_t * v_p, int64_t v_len);
lin_T_RtStringBuilder * lin_sb_new(void);
static void lin_fn_SbGrow(lin_T_RtStringBuilder * v_sbPtr, int64_t v_extra);
void lin_sb_append(lin_T_RtStringBuilder * v_sbPtr, lin_T_RtString v_s);
static void lin_fn_SbAppendCstrLen(lin_T_RtStringBuilder * v_sbPtr, char * v_p, int64_t v_len);
void lin_sb_append_i64(lin_T_RtStringBuilder * v_sbPtr, int64_t v_n);
void lin_sb_append_u64(lin_T_RtStringBuilder * v_sbPtr, uint64_t v_n);
void lin_sb_append_f64(lin_T_RtStringBuilder * v_sbPtr, double v_v);
void lin_sb_append_bool(lin_T_RtStringBuilder * v_sbPtr, bool v_b);
void lin_sb_append_char(lin_T_RtStringBuilder * v_sbPtr, uint32_t v_c);
void lin_sb_append_rune(lin_T_RtStringBuilder * v_sbPtr, uint32_t v_cp);
int64_t lin_sb_len(lin_T_RtStringBuilder * v_sbPtr);
lin_T_RtString lin_sb_build(lin_T_RtStringBuilder * v_sbPtr);
void lin_print_i64(int64_t v_v, bool v_nl);
void lin_print_u64(uint64_t v_v, bool v_nl);
void lin_print_f64(double v_v, bool v_nl);
void lin_print_bool(bool v_v, bool v_nl);
void lin_print_char(uint32_t v_v, bool v_nl);
void lin_print_str(lin_T_RtString v_s, bool v_nl);
lin_T_RtMutex * lin_mutex_new_traced(size_t v_valSizeIn, void * v_initVal, int v_valKind, lin_T_RtTypeDesc * v_valDesc);
lin_T_RtMutex * lin_mutex_new(void);
void * lin_mutex_val_ptr(lin_T_RtMutex * v_mPtr);
void lin_mutex_lock(lin_T_RtMutex * v_mPtr);
void lin_mutex_unlock(lin_T_RtMutex * v_mPtr);
lin_T_RtChannel * lin_chan_new_traced(size_t v_elemSizeIn, int64_t v_capIn, int v_elemKind, lin_T_RtTypeDesc * v_elemDesc);
static void lin_fn_NotifyChanWaiters(lin_T_RtChannel * v_chPtr);
bool lin_chan_send_res(lin_T_RtChannel * v_chPtr, void * v_val);
int lin_chan_try_send(lin_T_RtChannel * v_chPtr, void * v_val);
bool lin_chan_recv(lin_T_RtChannel * v_chPtr, void * v_outVal);
int lin_chan_try_recv(lin_T_RtChannel * v_chPtr, void * v_outVal);
void lin_chan_close(lin_T_RtChannel * v_chPtr);
int64_t lin_chan_len(lin_T_RtChannel * v_chPtr);
int64_t lin_chan_cap(lin_T_RtChannel * v_chPtr);
bool lin_chan_is_closed(lin_T_RtChannel * v_chPtr);
static lin_T_RtSelectSignal * lin_fn_EnsureSelectSignal(void);
static void lin_fn_SelectUnlockAll(lin_T_RtChannel * * v_uniqChans, int64_t v_uniqCount);
static int64_t lin_fn_SelectRunWithBufs(lin_T_RtSelectCase * v_casesPtr, int64_t v_count, bool v_hasDefault, bool * v_outOk, lin_T_RtChannel * * v_uniqChans, lin_T_RtChanWaitNode * v_waitNodes);
int64_t lin_chan_select(lin_T_RtSelectCase * v_casesPtr, int64_t v_count, bool v_hasDefault, bool * v_outOk);
static void lin_fn_LinTaskRecoverTramp(void * v_rawTask);
void lin_rt_task_run_and_cleanup(void * v_rawTask);
lin_T_RtTask * lin_task_spawn_traced(lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Unit v_fn, void * v_env, size_t v_resSizeIn, int v_resKind, lin_T_RtTypeDesc * v_resDesc);
void lin_task_join_val(lin_T_RtTask * v_tPtr, void * v_outRes);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern void * lin_plat_try_recover_unwind(char *, int64_t, lin_T_RtGcRootFrame * *, size_t *, size_t *, int *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern _Noreturn void lin_plat_recover_longjmp(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern bool lin_recover_run(lin_CF_CFunc_Fn_RawPtr__CVoid__Unit, void *, lin_T_RtString *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern bool lin_plat_test_active(void);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern _Noreturn void lin_test_fail(lin_T_RtString);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
static lin_T_RtString lin_fn_RtStrLit(char * v_p, int64_t v_len);
static lin_T_RtString lin_fn_RtStrHeap(char * v_p, int64_t v_len);
static bool lin_fn_RtStrEq(lin_T_RtString v_a, lin_T_RtString v_b);
static const int lin_c_ELEM_RAW = ((int)0);
static const int lin_c_ELEM_PTR = ((int)1);
static const int lin_c_ELEM_STR = ((int)2);
static const int lin_c_ELEM_STRUCT = ((int)3);
static _Thread_local lin_Arr_U8_4096 lin_g_gDeferInline = ((lin_Arr_U8_4096){0});
static _Thread_local uint8_t * lin_g_gDeferBuf = ((uint8_t *)NULL);
static _Thread_local size_t lin_g_gDeferCap = ((uint64_t)0ULL);
static _Thread_local size_t lin_g_gDeferUsed = ((uint64_t)0ULL);
static _Thread_local size_t lin_g_gDeferTopOff = ((uint64_t)0ULL);
_Thread_local lin_T_RtGcRootFrame * lin_gc_top_frame = ((lin_T_RtGcRootFrame *)NULL);
static _Thread_local int lin_g_gGcInhibit = ((int)0);
static lin_T_RtGcHeader * lin_g_gGcHead = ((lin_T_RtGcHeader *)NULL);
static size_t lin_g_gGcLiveBytes = ((uint64_t)0ULL);
static size_t lin_g_gGcLiveCount = ((uint64_t)0ULL);
static size_t lin_g_gGcThreshold = (((int64_t)512) * ((int64_t)1024));
static int lin_g_gActiveThreads = ((int)0);
static lin_T_RtTypeDesc lin_g_gRawBytesDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"Bytes"), .f_size = ((size_t)(((int64_t)0))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)NULL) });
static lin_T_RtTypeDesc lin_g_gSbDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"StringBuilder"), .f_size = ((size_t)(((int64_t)sizeof(lin_T_RtStringBuilder)))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_TraceStringBuilder) });
static lin_T_RtTypeDesc lin_g_gListDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"List"), .f_size = ((size_t)(((int64_t)sizeof(lin_T_RtList)))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_TraceList) });
static lin_T_RtTypeDesc lin_g_gMapDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"Map"), .f_size = ((size_t)(((int64_t)sizeof(lin_T_RtMap)))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_TraceMap) });
static lin_T_RtTypeDesc lin_g_gChanDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"Channel"), .f_size = ((size_t)(((int64_t)sizeof(lin_T_RtChannel)))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_TraceChannel) });
static lin_T_RtTypeDesc lin_g_gMutexDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"Mutex"), .f_size = ((size_t)(((int64_t)sizeof(lin_T_RtMutex)))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_TraceMutex) });
static lin_T_RtTypeDesc lin_g_gTaskDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"Task"), .f_size = ((size_t)(((int64_t)sizeof(lin_T_RtTask)))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_TraceTask) });
static int64_t lin_g_gTestTmpSeq = ((int64_t)0);
static void * lin_g_gBenchSink = ((void *)NULL);
static int lin_g_gArgc = ((int)(((int64_t)0)));
static char * * lin_g_gArgv = ((char * *)NULL);
static lin_Arr_U64_4 lin_g_gUnixGcOnce = ((lin_Arr_U64_4){0});
static lin_Arr_U64_8 lin_g_gUnixGcMutex = ((lin_Arr_U64_8){0});
static _Thread_local lin_T_RtSelectSignal lin_g_gSelectSignal = ((lin_T_RtSelectSignal){ .f_lock = ((void *)NULL), .f_cond = ((void *)NULL), .f_notified = false, .f_inited = false });
static _Thread_local uint64_t lin_g_gSelectRng = ((uint64_t)0x9E3779B97F4A7C15ULL);


static void lin_fn_TraceStringBuilder(void * v_raw) {
    {
        lin_T_RtStringBuilder v_sb = (*(((lin_T_RtStringBuilder *)(v_raw))));
        lin_fn_GcMarkPtr(((void *)((v_sb).f_data)));
    }
}

static void lin_fn_TraceList(void * v_raw) {
    {
        lin_T_RtList v_l = (*(((lin_T_RtList *)(v_raw))));
        lin_fn_GcMarkPtr((v_l).f_data);
        if (((!((((v_l).f_data) == NULL))) && ((v_l).f_elemKind != lin_c_ELEM_RAW))) {
            uint8_t * v_arr = ((uint8_t *)((v_l).f_data));
            int64_t v_esz = ((int64_t)((v_l).f_elemSize));
            int64_t v_i = ((int64_t)0);
            while ((v_i < (v_l).f_len)) {
                lin_fn_GcMarkElem(((v_arr) + ((v_esz * v_i))), (v_l).f_elemKind, (v_l).f_elemDesc);
                v_i += ((int64_t)1);
            }
        }
    }
}

static void lin_fn_TraceMap(void * v_raw) {
    {
        lin_T_RtMap v_m = (*(((lin_T_RtMap *)(v_raw))));
        lin_fn_GcMarkPtr(((void *)((v_m).f_states)));
        lin_fn_GcMarkPtr(((void *)((v_m).f_keys)));
        lin_fn_GcMarkPtr(((void *)((v_m).f_vals)));
        if (((!((((v_m).f_states) == NULL))) && (((v_m).f_keyKind != lin_c_ELEM_RAW) || ((v_m).f_valKind != lin_c_ELEM_RAW)))) {
            int64_t v_ksz = ((int64_t)((v_m).f_keySize));
            int64_t v_vsz = ((int64_t)((v_m).f_valSize));
            int64_t v_i = ((int64_t)0);
            while ((v_i < (v_m).f_cap)) {
                if (((((v_m).f_states)[v_i]) == ((uint8_t)(((int64_t)1))))) {
                    if (((!((((v_m).f_keys) == NULL))) && ((v_m).f_keyKind != lin_c_ELEM_RAW))) {
                        lin_fn_GcMarkElem((((v_m).f_keys) + ((v_ksz * v_i))), (v_m).f_keyKind, (v_m).f_keyDesc);
                    }
                    if (((!((((v_m).f_vals) == NULL))) && ((v_m).f_valKind != lin_c_ELEM_RAW))) {
                        lin_fn_GcMarkElem((((v_m).f_vals) + ((v_vsz * v_i))), (v_m).f_valKind, (v_m).f_valDesc);
                    }
                }
                v_i += ((int64_t)1);
            }
        }
    }
}

static void lin_fn_TraceChannel(void * v_raw) {
    {
        lin_T_RtChannel v_ch = (*(((lin_T_RtChannel *)(v_raw))));
        lin_fn_GcMarkPtr(((void *)((v_ch).f_buf)));
        if (((!((((v_ch).f_buf) == NULL))) && ((v_ch).f_elemKind != lin_c_ELEM_RAW))) {
            int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
            int64_t v_i = ((int64_t)0);
            while ((v_i < (v_ch).f_count)) {
                int64_t v_idx = ((((v_ch).f_head + v_i)) % ((v_ch).f_cap));
                lin_fn_GcMarkElem((((v_ch).f_buf) + ((v_esz * v_idx))), (v_ch).f_elemKind, (v_ch).f_elemDesc);
                v_i += ((int64_t)1);
            }
        }
    }
}

static void lin_fn_TraceMutex(void * v_raw) {
    {
        lin_T_RtMutex v_m = (*(((lin_T_RtMutex *)(v_raw))));
        lin_fn_GcMarkPtr((v_m).f_val);
        if (((!((((v_m).f_val) == NULL))) && ((v_m).f_valKind != lin_c_ELEM_RAW))) {
            lin_fn_GcMarkElem(((uint8_t *)((v_m).f_val)), (v_m).f_valKind, (v_m).f_valDesc);
        }
    }
}

static void lin_fn_TraceTask(void * v_raw) {
    {
        lin_T_RtTask v_t = (*(((lin_T_RtTask *)(v_raw))));
        lin_fn_GcMarkPtr((v_t).f_env);
        lin_fn_GcMarkPtr((v_t).f_res);
        if (((!((((v_t).f_res) == NULL))) && ((v_t).f_resKind != lin_c_ELEM_RAW))) {
            lin_fn_GcMarkElem(((uint8_t *)((v_t).f_res)), (v_t).f_resKind, (v_t).f_resDesc);
        }
        if ((v_t).f_panicked) {
            lin_gc_mark_str((v_t).f_panicMsg);
        }
    }
}

lin_T_RtList * lin_list_new_traced(size_t v_elemSizeIn, int64_t v_initCapIn, int v_kind, lin_T_RtTypeDesc * v_elemDesc) {
    lin_T_RtList * _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtList * v_lPtr = ((lin_T_RtList *)(lin_fn_GcAllocRaw((&(lin_g_gListDesc)), ((size_t)(((int64_t)sizeof(lin_T_RtList)))))));
        size_t _lin_b2 = {0};
        if ((((int64_t)(v_elemSizeIn)) > ((int64_t)0))) {
            _lin_b2 = v_elemSizeIn;
        } else {
            _lin_b2 = ((size_t)(((int64_t)1)));
        }
        size_t v_esz = _lin_b2;
        int64_t _lin_b3 = {0};
        if ((v_initCapIn > ((int64_t)0))) {
            _lin_b3 = v_initCapIn;
        } else {
            _lin_b3 = ((int64_t)4);
        }
        int64_t v_cap = _lin_b3;
        void * v_data = lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)((((int64_t)(v_esz)) * v_cap))));
        (*(v_lPtr)) = ((lin_T_RtList){ .f_data = v_data, .f_len = ((int64_t)0), .f_cap = v_cap, .f_elemSize = v_esz, .f_elemKind = v_kind, .f_elemDesc = v_elemDesc });
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = v_lPtr;
    }
    lin_T_RtList * _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtList * lin_list_new(size_t v_elemSize, int64_t v_initCap) {
    lin_T_RtList * _lin_ret = lin_list_new_traced(v_elemSize, v_initCap, lin_c_ELEM_RAW, ((lin_T_RtTypeDesc *)NULL));
    return _lin_ret;
}

void lin_list_ensure(lin_T_RtList * v_lPtr, int64_t v_need) {
    {
        lin_T_RtList v_l = (*(v_lPtr));
        if ((v_need <= (v_l).f_cap)) {
            return;
        }
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        int64_t _lin_b1 = {0};
        if (((v_l).f_cap > ((int64_t)0))) {
            _lin_b1 = ((v_l).f_cap * ((int64_t)2));
        } else {
            _lin_b1 = ((int64_t)4);
        }
        int64_t v_ncap = _lin_b1;
        while ((v_ncap < v_need)) {
            v_ncap *= ((int64_t)2);
        }
        int64_t v_esz = ((int64_t)((v_l).f_elemSize));
        void * v_ndata = lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)((v_esz * v_ncap))));
        if ((((v_l).f_len > ((int64_t)0)) && (!((((v_l).f_data) == NULL))))) {
            memcpy(v_ndata, (v_l).f_data, ((size_t)((v_esz * (v_l).f_len))));
        }
        (v_l).f_data = v_ndata;
        (v_l).f_cap = v_ncap;
        (*(v_lPtr)) = v_l;
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
    }
}

void lin_list_check_bounds(int64_t v_idx, int64_t v_len) {
    if (((v_idx < ((int64_t)0)) || (v_idx >= v_len))) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            int64_t v_n = ((int64_t)(snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"index %lld out of bounds (len %lld)"), ((long long)(v_idx)), ((long long)(v_len)))));
            lin_panic(lin_fn_RtStrLit(v_p, v_n));
        }
    }
}

lin_T_RtSlice lin_list_slice(lin_T_RtList * v_lPtr, int64_t v_startIn, int64_t v_endIn) {
    lin_T_RtSlice _lin_b1 = {0};
    {
        lin_T_RtList v_l = (*(v_lPtr));
        int64_t v_start = v_startIn;
        int64_t v_end = v_endIn;
        if ((v_start < ((int64_t)0))) {
            v_start = ((int64_t)0);
        }
        if ((v_end > (v_l).f_len)) {
            v_end = (v_l).f_len;
        }
        if ((v_start > v_end)) {
            v_start = v_end;
        }
        int64_t v_esz = ((int64_t)((v_l).f_elemSize));
        void * v_ptr = ((void *)(((((uint8_t *)((v_l).f_data))) + ((v_esz * v_start)))));
        _lin_b1 = ((lin_T_RtSlice){ .f_data = v_ptr, .f_len = (v_end - v_start) });
    }
    lin_T_RtSlice _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtSlice lin_slice_sub(lin_T_RtSlice v_s, int64_t v_startIn, int64_t v_endIn, size_t v_elemSize) {
    int64_t v_start = v_startIn;
    int64_t v_end = v_endIn;
    if ((v_start < ((int64_t)0))) {
        v_start = ((int64_t)0);
    }
    if ((v_end > (v_s).f_len)) {
        v_end = (v_s).f_len;
    }
    if ((v_start > v_end)) {
        v_start = v_end;
    }
    lin_T_RtSlice _lin_b1 = {0};
    {
        void * v_ptr = ((void *)(((((uint8_t *)((v_s).f_data))) + ((((int64_t)(v_elemSize)) * v_start)))));
        _lin_b1 = ((lin_T_RtSlice){ .f_data = v_ptr, .f_len = (v_end - v_start) });
    }
    lin_T_RtSlice _lin_ret = _lin_b1;
    return _lin_ret;
}

uint64_t lin_hash_i64(void * v_key) {
    uint64_t _lin_b1 = {0};
    {
        uint64_t v_x = ((uint64_t)0ULL);
        memcpy(((void *)((&(v_x)))), v_key, ((size_t)(((int64_t)sizeof(int64_t)))));
        v_x = (v_x ^ (v_x >> ((int64_t)33)));
        v_x = (v_x * ((uint64_t)0xff51afd7ed558ccdULL));
        v_x = (v_x ^ (v_x >> ((int64_t)33)));
        _lin_b1 = v_x;
    }
    uint64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_eq_i64_ptr(void * v_a, void * v_b) {
    bool _lin_b1 = {0};
    {
        int64_t v_x = ((int64_t)0);
        int64_t v_y = ((int64_t)0);
        memcpy(((void *)((&(v_x)))), v_a, ((size_t)(((int64_t)sizeof(int64_t)))));
        memcpy(((void *)((&(v_y)))), v_b, ((size_t)(((int64_t)sizeof(int64_t)))));
        _lin_b1 = (v_x == v_y);
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

uint64_t lin_hash_str(void * v_key) {
    uint64_t _lin_b1 = {0};
    {
        lin_T_RtString * v_s = ((lin_T_RtString *)(v_key));
        uint64_t v_h = ((uint64_t)14695981039346656037ULL);
        uint8_t * v_p = ((uint8_t *)((v_s)->f_data));
        int64_t v_n = (v_s)->f_len;
        int64_t v_i = ((int64_t)0);
        while ((v_i < v_n)) {
            v_h = (v_h ^ ((uint64_t)(((v_p)[v_i]))));
            v_h = (v_h * ((uint64_t)1099511628211ULL));
            v_i += ((int64_t)1);
        }
        _lin_b1 = v_h;
    }
    uint64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_eq_str_ptr(void * v_a, void * v_b) {
    bool _lin_b1 = {0};
    {
        lin_T_RtString * v_x = ((lin_T_RtString *)(v_a));
        lin_T_RtString * v_y = ((lin_T_RtString *)(v_b));
        if (((v_x)->f_len != (v_y)->f_len)) {
            bool _lin_ret = false;
            return _lin_ret;
        }
        if ((((v_x)->f_len == ((int64_t)0)) || (((int64_t)(uintptr_t)((v_x)->f_data)) == ((int64_t)(uintptr_t)((v_y)->f_data))))) {
            bool _lin_ret = true;
            return _lin_ret;
        }
        uint8_t * v_px = ((uint8_t *)((v_x)->f_data));
        uint8_t * v_py = ((uint8_t *)((v_y)->f_data));
        int64_t v_i = ((int64_t)0);
        while ((v_i < (v_x)->f_len)) {
            if ((((v_px)[v_i]) != ((v_py)[v_i]))) {
                bool _lin_ret = false;
                return _lin_ret;
            }
            v_i += ((int64_t)1);
        }
        _lin_b1 = true;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtMap * lin_map_new_traced2(size_t v_keySizeIn, size_t v_valSize, lin_CF_CFunc_Fn_RawPtr__CVoid__U64 v_hashFn, lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool v_eqFn, int v_keyKind, lin_T_RtTypeDesc * v_keyDesc, int v_valKind, lin_T_RtTypeDesc * v_valDesc) {
    lin_T_RtMap * _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtMap * v_mPtr = ((lin_T_RtMap *)(lin_fn_GcAllocRaw((&(lin_g_gMapDesc)), ((size_t)(((int64_t)sizeof(lin_T_RtMap)))))));
        size_t _lin_b2 = {0};
        if ((((int64_t)(v_keySizeIn)) > ((int64_t)0))) {
            _lin_b2 = v_keySizeIn;
        } else {
            _lin_b2 = ((size_t)(((int64_t)1)));
        }
        size_t v_ksz = _lin_b2;
        (*(v_mPtr)) = ((lin_T_RtMap){ .f_states = ((uint8_t *)NULL), .f_keys = ((uint8_t *)NULL), .f_vals = ((uint8_t *)NULL), .f_len = ((int64_t)0), .f_cap = ((int64_t)0), .f_keySize = v_ksz, .f_valSize = v_valSize, .f_hash = v_hashFn, .f_eq = v_eqFn, .f_keyKind = v_keyKind, .f_keyDesc = v_keyDesc, .f_valKind = v_valKind, .f_valDesc = v_valDesc });
        lin_fn_MapAllocBuckets(v_mPtr, ((int64_t)16));
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = v_mPtr;
    }
    lin_T_RtMap * _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtMap * lin_map_new_traced(size_t v_keySizeIn, size_t v_valSize, lin_CF_CFunc_Fn_RawPtr__CVoid__U64 v_hashFn, lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool v_eqFn, int v_keyKind, int v_valKind, lin_T_RtTypeDesc * v_valDesc) {
    lin_T_RtMap * _lin_ret = lin_map_new_traced2(v_keySizeIn, v_valSize, v_hashFn, v_eqFn, v_keyKind, ((lin_T_RtTypeDesc *)NULL), v_valKind, v_valDesc);
    return _lin_ret;
}

lin_T_RtMap * lin_map_new(size_t v_keySize, size_t v_valSize, lin_CF_CFunc_Fn_RawPtr__CVoid__U64 v_hashFn, lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool v_eqFn) {
    lin_T_RtMap * _lin_ret = lin_map_new_traced(v_keySize, v_valSize, v_hashFn, v_eqFn, lin_c_ELEM_RAW, lin_c_ELEM_RAW, ((lin_T_RtTypeDesc *)NULL));
    return _lin_ret;
}

void lin_map_set(lin_T_RtMap * v_mPtr, void * v_key, void * v_val) {
    {
        lin_T_RtMap v_m = (*(v_mPtr));
        if (((((v_m).f_len + ((int64_t)1)) * ((int64_t)10)) >= ((v_m).f_cap * ((int64_t)7)))) {
            lin_fn_MapRehash(v_mPtr, ((v_m).f_cap * ((int64_t)2)));
            v_m = (*(v_mPtr));
        }
        uint64_t v_mask = ((uint64_t)(((v_m).f_cap - ((int64_t)1))));
        uint64_t v_idx = (((v_m).f_hash)(v_key) & v_mask);
        int64_t v_ksz = ((int64_t)((v_m).f_keySize));
        int64_t v_vsz = ((int64_t)((v_m).f_valSize));
        int64_t v_firstTomb = (-((int64_t)1));
        int64_t v_step = ((int64_t)0);
        while ((v_step < (v_m).f_cap)) {
            int64_t v_slot = ((int64_t)(((v_idx + ((uint64_t)(v_step))) & v_mask)));
            uint8_t v_st = (((v_m).f_states)[v_slot]);
            if ((v_st == ((uint8_t)(((int64_t)0))))) {
                int64_t _lin_b1 = {0};
                if ((v_firstTomb >= ((int64_t)0))) {
                    _lin_b1 = v_firstTomb;
                } else {
                    _lin_b1 = v_slot;
                }
                int64_t v_dst = _lin_b1;
                (((v_m).f_states)[v_dst]) = ((uint8_t)(((int64_t)1)));
                memcpy(((void *)((((v_m).f_keys) + ((v_ksz * v_dst))))), v_key, (v_m).f_keySize);
                if (((v_vsz == ((int64_t)8)) && (!(((v_val) == NULL))))) {
                    (*(((int64_t *)((((v_m).f_vals) + ((((int64_t)8) * v_dst))))))) = (*(((int64_t *)(v_val))));
                } else {
                    if (((v_vsz > ((int64_t)0)) && (!(((v_val) == NULL))))) {
                        memcpy(((void *)((((v_m).f_vals) + ((v_vsz * v_dst))))), v_val, (v_m).f_valSize);
                    }
                }
                (v_m).f_len += ((int64_t)1);
                (*(v_mPtr)) = v_m;
                return;
            }
            if ((v_st == ((uint8_t)(((int64_t)2))))) {
                if ((v_firstTomb < ((int64_t)0))) {
                    v_firstTomb = v_slot;
                }
                v_step += ((int64_t)1);
                continue;
            }
            if (((v_m).f_eq)(((void *)((((v_m).f_keys) + ((v_ksz * v_slot))))), v_key)) {
                if (((v_vsz == ((int64_t)8)) && (!(((v_val) == NULL))))) {
                    (*(((int64_t *)((((v_m).f_vals) + ((((int64_t)8) * v_slot))))))) = (*(((int64_t *)(v_val))));
                } else {
                    if (((v_vsz > ((int64_t)0)) && (!(((v_val) == NULL))))) {
                        memcpy(((void *)((((v_m).f_vals) + ((v_vsz * v_slot))))), v_val, (v_m).f_valSize);
                    }
                }
                return;
            }
            v_step += ((int64_t)1);
        }
        if ((v_firstTomb >= ((int64_t)0))) {
            (((v_m).f_states)[v_firstTomb]) = ((uint8_t)(((int64_t)1)));
            memcpy(((void *)((((v_m).f_keys) + ((v_ksz * v_firstTomb))))), v_key, (v_m).f_keySize);
            if (((v_vsz > ((int64_t)0)) && (!(((v_val) == NULL))))) {
                memcpy(((void *)((((v_m).f_vals) + ((v_vsz * v_firstTomb))))), v_val, (v_m).f_valSize);
            }
            (v_m).f_len += ((int64_t)1);
            (*(v_mPtr)) = v_m;
            lin_fn_MapRehash(v_mPtr, (v_m).f_cap);
        }
    }
}

bool lin_map_get(lin_T_RtMap * v_mPtr, void * v_key, void * v_outVal) {
    int64_t v_slot = lin_fn_MapFind(v_mPtr, v_key);
    if ((v_slot < ((int64_t)0))) {
        bool _lin_ret = false;
        return _lin_ret;
    }
    bool _lin_b1 = {0};
    {
        lin_T_RtMap v_m = (*(v_mPtr));
        int64_t v_vsz = ((int64_t)((v_m).f_valSize));
        if (((v_vsz == ((int64_t)8)) && (!(((v_outVal) == NULL))))) {
            (*(((int64_t *)(v_outVal)))) = (*(((int64_t *)((((v_m).f_vals) + ((((int64_t)8) * v_slot)))))));
        } else {
            if (((v_vsz > ((int64_t)0)) && (!(((v_outVal) == NULL))))) {
                memcpy(v_outVal, ((void *)((((v_m).f_vals) + ((v_vsz * v_slot))))), (v_m).f_valSize);
            }
        }
        _lin_b1 = true;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_map_has(lin_T_RtMap * v_mPtr, void * v_key) {
    bool _lin_ret = (lin_fn_MapFind(v_mPtr, v_key) >= ((int64_t)0));
    return _lin_ret;
}

bool lin_map_delete(lin_T_RtMap * v_mPtr, void * v_key) {
    int64_t v_slot = lin_fn_MapFind(v_mPtr, v_key);
    if ((v_slot < ((int64_t)0))) {
        bool _lin_ret = false;
        return _lin_ret;
    }
    bool _lin_b1 = {0};
    {
        lin_T_RtMap v_m = (*(v_mPtr));
        (((v_m).f_states)[v_slot]) = ((uint8_t)(((int64_t)2)));
        (v_m).f_len -= ((int64_t)1);
        (*(v_mPtr)) = v_m;
        _lin_b1 = true;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

int64_t lin_map_len(lin_T_RtMap * v_mPtr) {
    int64_t _lin_ret = (v_mPtr)->f_len;
    return _lin_ret;
}

int64_t lin_map_cap(lin_T_RtMap * v_mPtr) {
    int64_t _lin_ret = (v_mPtr)->f_cap;
    return _lin_ret;
}

bool lin_map_entry_at(lin_T_RtMap * v_mPtr, int64_t v_idx, void * v_outKey, void * v_outVal) {
    bool _lin_b1 = {0};
    {
        lin_T_RtMap v_m = (*(v_mPtr));
        if (((v_idx < ((int64_t)0)) || (v_idx >= (v_m).f_cap))) {
            bool _lin_ret = false;
            return _lin_ret;
        }
        if (((((v_m).f_states)[v_idx]) != ((uint8_t)(((int64_t)1))))) {
            bool _lin_ret = false;
            return _lin_ret;
        }
        int64_t v_ksz = ((int64_t)((v_m).f_keySize));
        int64_t v_vsz = ((int64_t)((v_m).f_valSize));
        if (((v_ksz > ((int64_t)0)) && (!(((v_outKey) == NULL))))) {
            memcpy(v_outKey, ((void *)((((v_m).f_keys) + ((v_ksz * v_idx))))), (v_m).f_keySize);
        }
        if (((v_vsz > ((int64_t)0)) && (!(((v_outVal) == NULL))))) {
            memcpy(v_outVal, ((void *)((((v_m).f_vals) + ((v_vsz * v_idx))))), (v_m).f_valSize);
        }
        _lin_b1 = true;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

size_t lin_defer_mark(void) {
    size_t _lin_ret = lin_g_gDeferTopOff;
    return _lin_ret;
}

void lin_defer_push(lin_CF_CFunc_Fn_RawPtr__CVoid__Unit v_fn, lin_CF_CFunc_Fn_RawPtr__CVoid__Unit v_trace, void * v_env, size_t v_envSize) {
    {
        if (((lin_g_gDeferBuf) == NULL)) {
            lin_g_gDeferBuf = ((uint8_t *)((lin_g_gDeferInline).data));
            lin_g_gDeferCap = ((size_t)(((int64_t)4096)));
            lin_g_gDeferUsed = ((size_t)(((int64_t)16)));
            lin_g_gDeferTopOff = ((size_t)(((int64_t)0)));
        } else {
            if ((((int64_t)(lin_g_gDeferUsed)) < ((int64_t)16))) {
                lin_g_gDeferUsed = ((size_t)(((int64_t)16)));
            }
        }
        int64_t v_esz = ((int64_t)(v_envSize));
        int64_t v_alignedEnv = ((((v_esz + ((int64_t)15))) / (((int64_t)16))) * ((int64_t)16));
        int64_t v_entrySize = ((int64_t)sizeof(lin_T_RtDeferEntry));
        int64_t v_stride = (v_entrySize + v_alignedEnv);
        int64_t v_usedI = ((int64_t)(lin_g_gDeferUsed));
        int64_t v_capI = ((int64_t)(lin_g_gDeferCap));
        if (((v_usedI + v_stride) > v_capI)) {
            int64_t v_ncap = (v_capI * ((int64_t)2));
            while ((v_ncap < (v_usedI + v_stride))) {
                v_ncap *= ((int64_t)2);
            }
            uint8_t * v_inlinePtr = ((uint8_t *)((lin_g_gDeferInline).data));
            if ((((int64_t)(uintptr_t)(lin_g_gDeferBuf)) == ((int64_t)(uintptr_t)(v_inlinePtr)))) {
                uint8_t * v_nbuf = ((uint8_t *)(calloc(((size_t)(((int64_t)1))), ((size_t)(v_ncap)))));
                if (((v_nbuf) == NULL)) {
                    char * v_errMsg = ((char *)"lin runtime: out of defer stack memory\n");
                    lin_plat_write_stderr(v_errMsg, ((int64_t)(strlen(v_errMsg))), false);
                    abort();
                }
                memcpy(((void *)(v_nbuf)), ((void *)(v_inlinePtr)), lin_g_gDeferUsed);
                lin_g_gDeferBuf = v_nbuf;
            } else {
                uint8_t * v_nbuf = ((uint8_t *)(realloc(((void *)(lin_g_gDeferBuf)), ((size_t)(v_ncap)))));
                if (((v_nbuf) == NULL)) {
                    char * v_errMsg = ((char *)"lin runtime: out of defer stack memory\n");
                    lin_plat_write_stderr(v_errMsg, ((int64_t)(strlen(v_errMsg))), false);
                    abort();
                }
                lin_g_gDeferBuf = v_nbuf;
            }
            lin_g_gDeferCap = ((size_t)(v_ncap));
        }
        size_t v_off = lin_g_gDeferUsed;
        lin_T_RtDeferEntry * v_entryPtr = ((lin_T_RtDeferEntry *)(((lin_g_gDeferBuf) + (((int64_t)(v_off))))));
        (*(v_entryPtr)) = ((lin_T_RtDeferEntry){ .f_fn = v_fn, .f_trace = v_trace, .f_prevTopOff = lin_g_gDeferTopOff, .f_prevUsed = v_off, .f_envSize = v_envSize, .f_pad = ((size_t)(((int64_t)0))) });
        if (((!(((v_env) == NULL))) && (v_esz > ((int64_t)0)))) {
            void * v_dstEnv = ((void *)(((v_entryPtr) + (((int64_t)1)))));
            memcpy(v_dstEnv, v_env, v_envSize);
        }
        lin_g_gDeferTopOff = v_off;
        lin_g_gDeferUsed = ((size_t)((v_usedI + v_stride)));
    }
}

void lin_defer_run_until(size_t v_mark) {
    {
        while (((((int64_t)(lin_g_gDeferTopOff)) != ((int64_t)(v_mark))) && (((int64_t)(lin_g_gDeferTopOff)) != ((int64_t)0)))) {
            size_t v_off = lin_g_gDeferTopOff;
            lin_T_RtDeferEntry v_cur = (*(((lin_T_RtDeferEntry *)(((lin_g_gDeferBuf) + (((int64_t)(v_off))))))));
            void * _lin_b1 = {0};
            if ((((int64_t)((v_cur).f_envSize)) > ((int64_t)0))) {
                _lin_b1 = ((void *)(((((lin_g_gDeferBuf) + (((int64_t)(v_off))))) + (((int64_t)sizeof(lin_T_RtDeferEntry))))));
            } else {
                _lin_b1 = ((void *)NULL);
            }
            void * v_envPtr = _lin_b1;
            lin_g_gDeferTopOff = (v_cur).f_prevTopOff;
            if ((!((((v_cur).f_fn) == NULL)))) {
                ((v_cur).f_fn)(v_envPtr);
            }
            if ((((int64_t)(lin_g_gDeferTopOff)) == ((int64_t)((v_cur).f_prevTopOff)))) {
                lin_g_gDeferUsed = (v_cur).f_prevUsed;
            }
        }
    }
}

size_t lin_rt_defer_used(void) {
    size_t _lin_ret = lin_g_gDeferUsed;
    return _lin_ret;
}

void lin_rt_defer_restore(size_t v_topOff, size_t v_used) {
    {
        lin_g_gDeferTopOff = v_topOff;
        if ((!(((lin_g_gDeferBuf) == NULL)))) {
            size_t _lin_b1 = {0};
            if ((((int64_t)(v_used)) >= ((int64_t)16))) {
                _lin_b1 = v_used;
            } else {
                _lin_b1 = ((size_t)(((int64_t)16)));
            }
            lin_g_gDeferUsed = _lin_b1;
        }
    }
}

void lin_gc_mark(void * v_payload) {
    lin_fn_GcMarkPtr(v_payload);
}

void lin_gc_mark_str(lin_T_RtString v_s) {
    {
        if ((((v_s).f_heap != ((uint8_t)(((int64_t)0)))) && (!((((v_s).f_data) == NULL))))) {
            lin_fn_GcMarkPtr(((void *)((v_s).f_data)));
        }
    }
}

void lin_gc_trace_str(void * v_raw) {
    {
        lin_gc_mark_str((*(((lin_T_RtString *)(v_raw)))));
    }
}

void lin_gc_collect(void) {
    {
        lin_plat_gc_lock();
        if ((((int64_t)(lin_g_gActiveThreads)) == ((int64_t)0))) {
            lin_fn_GcCollectLocked();
        }
        lin_plat_gc_unlock();
    }
}

void * lin_gc_alloc(lin_T_RtTypeDesc * v_desc) {
    void * _lin_b1 = {0};
    {
        int64_t _lin_b2 = {0};
        if ((!(((v_desc) == NULL)))) {
            _lin_b2 = ((int64_t)((v_desc)->f_size));
        } else {
            _lin_b2 = ((int64_t)0);
        }
        int64_t v_sz = _lin_b2;
        if ((v_sz == ((int64_t)0))) {
            v_sz = ((int64_t)1);
        }
        _lin_b1 = lin_fn_GcAllocRaw(v_desc, ((size_t)(v_sz)));
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_gc_shutdown(void) {
    {
        lin_T_RtGcHeader * v_cur = lin_g_gGcHead;
        while ((!(((v_cur) == NULL)))) {
            lin_T_RtGcHeader * v_next = (v_cur)->f_next;
            free(((void *)(v_cur)));
            v_cur = v_next;
        }
        lin_g_gGcHead = ((lin_T_RtGcHeader *)NULL);
        lin_g_gGcLiveBytes = ((size_t)(((int64_t)0)));
        lin_g_gGcLiveCount = ((size_t)(((int64_t)0)));
        lin_fn_DeferCleanupThread();
    }
}

size_t lin_gc_live_objects(void) {
    size_t _lin_ret = lin_g_gGcLiveCount;
    return _lin_ret;
}

int lin_rt_gc_inhibit_get(void) {
    int _lin_ret = lin_g_gGcInhibit;
    return _lin_ret;
}

void lin_rt_gc_inhibit_set(int v_v) {
    {
        lin_g_gGcInhibit = v_v;
    }
}

void * lin_rt_gc_alloc_bytes(size_t v_sz) {
    void * _lin_ret = lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), v_sz);
    return _lin_ret;
}

_Noreturn void lin_os_exit(int64_t v_code) {
    lin_gc_shutdown();
    exit(((int)(v_code)));
}

_Noreturn void lin_panic(lin_T_RtString v_msg) {
    {
        lin_T_RtGcRootFrame * v_savedTop = ((lin_T_RtGcRootFrame *)NULL);
        size_t v_savedDeferTop = ((size_t)(((int64_t)0)));
        size_t v_savedDeferUsed = ((size_t)(((int64_t)0)));
        int v_savedInhibit = ((int)(((int64_t)0)));
        void * v_rf = lin_plat_try_recover_unwind((v_msg).f_data, (v_msg).f_len, (&(v_savedTop)), (&(v_savedDeferTop)), (&(v_savedDeferUsed)), (&(v_savedInhibit)));
        if ((!(((v_rf) == NULL)))) {
            lin_defer_run_until(v_savedDeferTop);
            lin_rt_defer_restore(v_savedDeferTop, v_savedDeferUsed);
            lin_gc_top_frame = v_savedTop;
            lin_g_gGcInhibit = v_savedInhibit;
            lin_plat_recover_longjmp(v_rf);
        }
        if (lin_plat_test_active()) {
            lin_test_fail(v_msg);
        }
        lin_defer_run_until(((size_t)(((int64_t)0))));
        lin_plat_write_panic((v_msg).f_data, (v_msg).f_len);
        lin_gc_shutdown();
        exit(((int)(((int64_t)1))));
    }
}

void lin_assert(bool v_cond, lin_T_RtString v_msg) {
    if ((!(v_cond))) {
        lin_test_fail(v_msg);
    }
}

void lin_assert_eq_i64(int64_t v_actual, int64_t v_expected) {
    if ((v_actual != v_expected)) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"AssertEq failed: actual=%lld, expected=%lld"), ((long long)(v_actual)), ((long long)(v_expected)));
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_eq_f64(double v_actual, double v_expected) {
    if ((v_actual != v_expected)) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"AssertEq failed: actual=%g, expected=%g"), v_actual, v_expected);
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_eq_bool(bool v_actual, bool v_expected) {
    if ((v_actual != v_expected)) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            char * _lin_b1 = {0};
            if (v_actual) {
                _lin_b1 = ((char *)"true");
            } else {
                _lin_b1 = ((char *)"false");
            }
            char * v_astr = _lin_b1;
            char * _lin_b2 = {0};
            if (v_expected) {
                _lin_b2 = ((char *)"true");
            } else {
                _lin_b2 = ((char *)"false");
            }
            char * v_estr = _lin_b2;
            snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"AssertEq failed: actual=%s, expected=%s"), v_astr, v_estr);
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_eq_str(lin_T_RtString v_actual, lin_T_RtString v_expected) {
    if ((!(lin_fn_RtStrEq(v_actual, v_expected)))) {
        {
            lin_Arr_CChar_512 v_buf = ((lin_Arr_CChar_512){0});
            char * v_p = ((char *)((v_buf).data));
            int _lin_b1 = {0};
            if (((v_actual).f_len > ((int64_t)180))) {
                _lin_b1 = ((int)(((int64_t)180)));
            } else {
                _lin_b1 = ((int)((v_actual).f_len));
            }
            int v_alen = _lin_b1;
            int _lin_b2 = {0};
            if (((v_expected).f_len > ((int64_t)180))) {
                _lin_b2 = ((int)(((int64_t)180)));
            } else {
                _lin_b2 = ((int)((v_expected).f_len));
            }
            int v_elen = _lin_b2;
            char * _lin_b3 = {0};
            if ((!((((v_actual).f_data) == NULL)))) {
                _lin_b3 = (v_actual).f_data;
            } else {
                _lin_b3 = ((char *)"");
            }
            char * v_ap = _lin_b3;
            char * _lin_b4 = {0};
            if ((!((((v_expected).f_data) == NULL)))) {
                _lin_b4 = (v_expected).f_data;
            } else {
                _lin_b4 = ((char *)"");
            }
            char * v_ep = _lin_b4;
            snprintf(v_p, ((size_t)(((int64_t)512))), ((char *)"AssertEq failed: actual=\"%.*s\", expected=\"%.*s\""), v_alen, v_ap, v_elen, v_ep);
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_ne_i64(int64_t v_actual, int64_t v_expected) {
    if ((v_actual == v_expected)) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"AssertNe failed: both equal %lld"), ((long long)(v_actual)));
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_ne_f64(double v_actual, double v_expected) {
    if ((v_actual == v_expected)) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"AssertNe failed: both equal %g"), v_actual);
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_ne_bool(bool v_actual, bool v_expected) {
    if ((v_actual == v_expected)) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            char * _lin_b1 = {0};
            if (v_actual) {
                _lin_b1 = ((char *)"true");
            } else {
                _lin_b1 = ((char *)"false");
            }
            char * v_astr = _lin_b1;
            snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"AssertNe failed: both equal %s"), v_astr);
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_ne_str(lin_T_RtString v_actual, lin_T_RtString v_expected) {
    if (lin_fn_RtStrEq(v_actual, v_expected)) {
        {
            lin_Arr_CChar_512 v_buf = ((lin_Arr_CChar_512){0});
            char * v_p = ((char *)((v_buf).data));
            int _lin_b1 = {0};
            if (((v_actual).f_len > ((int64_t)200))) {
                _lin_b1 = ((int)(((int64_t)200)));
            } else {
                _lin_b1 = ((int)((v_actual).f_len));
            }
            int v_alen = _lin_b1;
            char * _lin_b2 = {0};
            if ((!((((v_actual).f_data) == NULL)))) {
                _lin_b2 = (v_actual).f_data;
            } else {
                _lin_b2 = ((char *)"");
            }
            char * v_ap = _lin_b2;
            snprintf(v_p, ((size_t)(((int64_t)512))), ((char *)"AssertNe failed: both equal \"%.*s\""), v_alen, v_ap);
            lin_fn_TestFailCstr(v_p);
        }
    }
}

lin_T_RtString lin_test_temp_dir(lin_T_RtString v_testName) {
    lin_T_RtString _lin_b1 = {0};
    {
        if (((v_testName).f_len < ((int64_t)0))) {
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        lin_g_gTestTmpSeq += ((int64_t)1);
        lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
        char * v_p = ((char *)((v_buf).data));
        int64_t v_len = ((int64_t)(snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)".lin/tmp/t_%lld"), ((long long)(lin_g_gTestTmpSeq)))));
        char * v_heap = lin_fn_GcAllocRawBytes((v_len + ((int64_t)1)));
        memcpy(((void *)(v_heap)), ((void *)(v_p)), ((size_t)((v_len + ((int64_t)1)))));
        lin_T_RtString v_dir = lin_fn_RtStrHeap(v_heap, v_len);
        lin_os_mkdir_all(v_dir);
        _lin_b1 = v_dir;
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_bench_keep(void * v_p) {
    {
        lin_g_gBenchSink = v_p;
        __asm__ volatile("" : : : "memory");
        (void)0;
    }
}

void lin_plat_gc_lock(void) {
    {
        pthread_once(((void *)(((uint64_t *)((lin_g_gUnixGcOnce).data)))), ((lin_CF_CFunc_Fn__Unit)lin_fn_UnixInitGcMutex));
        pthread_mutex_lock(((void *)(((uint64_t *)((lin_g_gUnixGcMutex).data)))));
    }
}

void lin_plat_gc_unlock(void) {
    {
        pthread_mutex_unlock(((void *)(((uint64_t *)((lin_g_gUnixGcMutex).data)))));
    }
}

void lin_plat_write_stdout(char * v_data, int64_t v_len, bool v_nl) {
    lin_fn_UnixWriteFdRaw(((int)(((int64_t)1))), v_data, v_len, v_nl);
}

void lin_plat_write_stderr(char * v_data, int64_t v_len, bool v_nl) {
    lin_fn_UnixWriteFdRaw(((int)(((int64_t)2))), v_data, v_len, v_nl);
}

void lin_plat_write_panic(char * v_data, int64_t v_len) {
    {
        char * v_prefix = ((char *)"panic: ");
        lin_plat_write_stderr(v_prefix, ((int64_t)7), false);
        lin_plat_write_stderr(v_data, v_len, true);
    }
}

void lin_plat_flush_stdout(void) {
    {
        fflush(((void *)NULL));
    }
}

void lin_os_write_stdout(lin_T_RtString v_s) {
    {
        lin_plat_write_stdout((v_s).f_data, (v_s).f_len, false);
        fflush(((void *)NULL));
    }
}

lin_T_RtString lin_os_read_stdin_line(void) {
    lin_T_RtString _lin_b1 = {0};
    {
        int64_t v_cap = ((int64_t)128);
        int64_t v_len = ((int64_t)0);
        uint8_t * v_buf = ((uint8_t *)(calloc(((size_t)(((int64_t)1))), ((size_t)(v_cap)))));
        if (((v_buf) == NULL)) {
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        uint8_t v_b = ((uint8_t)(((int64_t)0)));
        while (lin_fn_PlatReadStdinByte((&(v_b)))) {
            if (((v_len + ((int64_t)1)) >= v_cap)) {
                int64_t v_ncap = (v_cap * ((int64_t)2));
                uint8_t * v_nbuf = ((uint8_t *)(realloc(((void *)(v_buf)), ((size_t)(v_ncap)))));
                if (((v_nbuf) == NULL)) {
                    break;
                }
                v_buf = v_nbuf;
                v_cap = v_ncap;
            }
            ((v_buf)[v_len]) = v_b;
            v_len += ((int64_t)1);
            if ((v_b == ((uint8_t)(((int64_t)10))))) {
                break;
            }
        }
        lin_T_RtString v_out = lin_str_from_bytes(v_buf, v_len);
        free(((void *)(v_buf)));
        _lin_b1 = v_out;
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_os_read_stdin_bytes(int64_t v_n) {
    if ((v_n <= ((int64_t)0))) {
        lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
        return _lin_ret;
    }
    lin_T_RtString _lin_b1 = {0};
    {
        fflush(((void *)NULL));
        uint8_t * v_buf = ((uint8_t *)(calloc(((size_t)(((int64_t)1))), ((size_t)(v_n)))));
        if (((v_buf) == NULL)) {
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        int64_t v_got = lin_fn_PlatReadStdinExact(v_buf, v_n);
        lin_T_RtString v_out = lin_str_from_bytes(v_buf, v_got);
        free(((void *)(v_buf)));
        _lin_b1 = v_out;
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_set_args(int v_argc, char * * v_argv) {
    {
        lin_g_gArgc = v_argc;
        lin_g_gArgv = v_argv;
    }
    lin_fn_PlatInitConsoleUtf8();
}

lin_T_RtList * lin_os_args(void) {
    lin_T_RtList * _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        int64_t _lin_b2 = {0};
        if ((((int64_t)(lin_g_gArgc)) > ((int64_t)0))) {
            _lin_b2 = ((int64_t)(lin_g_gArgc));
        } else {
            _lin_b2 = ((int64_t)1);
        }
        int64_t v_cap = _lin_b2;
        lin_T_RtList * v_out = lin_list_new_traced(((size_t)(((int64_t)sizeof(lin_T_RtString)))), v_cap, lin_c_ELEM_STR, ((lin_T_RtTypeDesc *)NULL));
        int64_t v_i = ((int64_t)0);
        while ((v_i < ((int64_t)(lin_g_gArgc)))) {
            char * v_argPtr = ((lin_g_gArgv)[v_i]);
            lin_T_RtString v_s = lin_str_from_cstr(((uint8_t *)(v_argPtr)));
            lin_fn_ListPushRtString(v_out, v_s);
            v_i += ((int64_t)1);
        }
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = v_out;
    }
    lin_T_RtList * _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_os_env(lin_T_RtString v_name) {
    lin_T_RtString _lin_b1 = {0};
    {
        uint8_t * v_cname = lin_str_to_cstr(v_name);
        char * v_val = getenv(((char *)(v_cname)));
        free(((void *)(v_cname)));
        _lin_b1 = lin_str_from_cstr(((uint8_t *)(v_val)));
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_os_read_file(lin_T_RtString v_path) {
    lin_T_RtString _lin_b1 = {0};
    {
        uint8_t * v_cpath = lin_str_to_cstr(v_path);
        void * v_fp = fopen(((char *)(v_cpath)), ((char *)"rb"));
        free(((void *)(v_cpath)));
        if (((v_fp) == NULL)) {
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        fseek(v_fp, ((long)(((int64_t)0))), ((int)(((int64_t)2))));
        int64_t v_sz = ((int64_t)(ftell(v_fp)));
        fseek(v_fp, ((long)(((int64_t)0))), ((int)(((int64_t)0))));
        if ((v_sz <= ((int64_t)0))) {
            fclose(v_fp);
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        uint8_t * v_tmp = ((uint8_t *)(calloc(((size_t)(((int64_t)1))), ((size_t)(v_sz)))));
        if (((v_tmp) == NULL)) {
            fclose(v_fp);
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        int64_t v_n = ((int64_t)(fread(((void *)(v_tmp)), ((size_t)(((int64_t)1))), ((size_t)(v_sz)), v_fp)));
        fclose(v_fp);
        lin_T_RtString v_out = lin_str_from_bytes(v_tmp, v_n);
        free(((void *)(v_tmp)));
        _lin_b1 = v_out;
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_os_write_file(lin_T_RtString v_path, lin_T_RtString v_content) {
    bool _lin_b1 = {0};
    {
        uint8_t * v_cpath = lin_str_to_cstr(v_path);
        void * v_fp = fopen(((char *)(v_cpath)), ((char *)"wb"));
        free(((void *)(v_cpath)));
        if (((v_fp) == NULL)) {
            bool _lin_ret = false;
            return _lin_ret;
        }
        bool v_ok = true;
        if ((((v_content).f_len > ((int64_t)0)) && (!((((v_content).f_data) == NULL))))) {
            int64_t v_n = ((int64_t)(fwrite(((void *)((v_content).f_data)), ((size_t)(((int64_t)1))), ((size_t)((v_content).f_len)), v_fp)));
            v_ok = (v_n == (v_content).f_len);
        }
        fclose(v_fp);
        _lin_b1 = v_ok;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

void * lin_fs_open(lin_T_RtString v_path, lin_T_RtString v_mode) {
    void * _lin_b1 = {0};
    {
        uint8_t * v_cpath = lin_str_to_cstr(v_path);
        uint8_t * v_cmode = lin_str_to_cstr(v_mode);
        void * v_fp = fopen(((char *)(v_cpath)), ((char *)(v_cmode)));
        free(((void *)(v_cpath)));
        free(((void *)(v_cmode)));
        _lin_b1 = v_fp;
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

int64_t lin_fs_write(void * v_fp, lin_T_RtString v_content) {
    if (((v_fp) == NULL)) {
        int64_t _lin_ret = (-((int64_t)1));
        return _lin_ret;
    }
    if ((((v_content).f_len <= ((int64_t)0)) || (((v_content).f_data) == NULL))) {
        int64_t _lin_ret = ((int64_t)0);
        return _lin_ret;
    }
    int64_t _lin_b1 = {0};
    {
        _lin_b1 = ((int64_t)(fwrite(((void *)((v_content).f_data)), ((size_t)(((int64_t)1))), ((size_t)((v_content).f_len)), v_fp)));
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_fs_read_chunk(void * v_fp, int64_t v_cap) {
    if ((((v_fp) == NULL) || (v_cap <= ((int64_t)0)))) {
        lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
        return _lin_ret;
    }
    lin_T_RtString _lin_b1 = {0};
    {
        uint8_t * v_buf = ((uint8_t *)(calloc(((size_t)(((int64_t)1))), ((size_t)(v_cap)))));
        if (((v_buf) == NULL)) {
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        int64_t v_n = ((int64_t)(fread(((void *)(v_buf)), ((size_t)(((int64_t)1))), ((size_t)(v_cap)), v_fp)));
        lin_T_RtString _lin_b2 = {0};
        if ((v_n > ((int64_t)0))) {
            _lin_b2 = lin_str_from_bytes(v_buf, v_n);
        } else {
            _lin_b2 = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
        }
        lin_T_RtString v_out = _lin_b2;
        free(((void *)(v_buf)));
        _lin_b1 = v_out;
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_fs_close(void * v_fp) {
    {
        if ((!(((v_fp) == NULL)))) {
            fclose(v_fp);
        }
    }
}

bool lin_os_is_dir(lin_T_RtString v_path) {
    bool _lin_b1 = {0};
    {
        uint8_t * v_cpath = lin_str_to_cstr(v_path);
        void * v_d = opendir(((char *)(v_cpath)));
        free(((void *)(v_cpath)));
        if ((!(((v_d) == NULL)))) {
            closedir(v_d);
            bool _lin_ret = true;
            return _lin_ret;
        }
        _lin_b1 = false;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtList * lin_os_list_dir(lin_T_RtString v_dir) {
    lin_T_RtList * _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtList * v_out = lin_list_new_traced(((size_t)(((int64_t)sizeof(lin_T_RtString)))), ((int64_t)8), lin_c_ELEM_STR, ((lin_T_RtTypeDesc *)NULL));
        uint8_t * v_cdir = lin_str_to_cstr(v_dir);
        void * v_d = opendir(((char *)(v_cdir)));
        free(((void *)(v_cdir)));
        if ((!(((v_d) == NULL)))) {
            while (true) {
                void * v_ent = readdir(v_d);
                if (((v_ent) == NULL)) {
                    break;
                }
                char * v_dName = ((char *)(((((uint8_t *)(v_ent))) + (lin_fn_UnixDirentNameOff()))));
                if ((!(lin_fn_IsDotOrDotDot(v_dName)))) {
                    lin_fn_ListPushRtString(v_out, lin_str_from_cstr(((uint8_t *)(v_dName))));
                }
            }
            closedir(v_d);
        }
        if (((v_out)->f_len > ((int64_t)1))) {
            lin_fn_PlatSortRtStrings(((lin_T_RtString *)((v_out)->f_data)), (v_out)->f_len);
        }
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = v_out;
    }
    lin_T_RtList * _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_os_mkdir_all(lin_T_RtString v_dir) {
    if (((v_dir).f_len <= ((int64_t)0))) {
        bool _lin_ret = false;
        return _lin_ret;
    }
    {
        uint8_t * v_buf = lin_str_to_cstr(v_dir);
        int64_t v_n = (v_dir).f_len;
        int64_t v_i = ((int64_t)1);
        while ((v_i < v_n)) {
            uint8_t v_ch = ((v_buf)[v_i]);
            if (((v_ch == ((uint8_t)47u)) || (v_ch == ((uint8_t)92u)))) {
                if ((!(((v_i == ((int64_t)2)) && (((v_buf)[((int64_t)1)]) == ((uint8_t)58u)))))) {
                    ((v_buf)[v_i]) = ((uint8_t)(((int64_t)0)));
                    lin_fn_PlatMkdirSingle(((char *)(v_buf)));
                    ((v_buf)[v_i]) = v_ch;
                }
            }
            v_i += ((int64_t)1);
        }
        lin_fn_PlatMkdirSingle(((char *)(v_buf)));
        free(((void *)(v_buf)));
    }
    bool _lin_ret = lin_os_is_dir(v_dir);
    return _lin_ret;
}

bool lin_os_remove(lin_T_RtString v_path) {
    bool _lin_b1 = {0};
    {
        uint8_t * v_cpath = lin_str_to_cstr(v_path);
        bool v_ok = (remove(((char *)(v_cpath))) == ((int)(((int64_t)0))));
        free(((void *)(v_cpath)));
        _lin_b1 = v_ok;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

int64_t lin_os_now_nanos(void) {
    int64_t _lin_b1 = {0};
    {
        lin_Arr_I64_2 v_ts = ((lin_Arr_I64_2){0});
        clock_gettime(((int)(((int64_t)6))), ((int64_t *)((v_ts).data)));
        _lin_b1 = ((((v_ts).data[((int64_t)0)]) * ((int64_t)1000000000)) + ((v_ts).data[((int64_t)1)]));
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

int64_t lin_os_run_cmd(lin_T_RtString v_cmd) {
    int64_t _lin_b1 = {0};
    {
        uint8_t * v_ccmd = lin_str_to_cstr(v_cmd);
        int64_t v_rc = ((int64_t)(system(((char *)(v_ccmd)))));
        free(((void *)(v_ccmd)));
        if ((v_rc < ((int64_t)0))) {
            int64_t _lin_ret = (-((int64_t)1));
            return _lin_ret;
        }
        int64_t v_sig = (v_rc & ((int64_t)0x7F));
        if ((v_sig != ((int64_t)0))) {
            int64_t _lin_ret = (((int64_t)128) + v_sig);
            return _lin_ret;
        }
        _lin_b1 = ((v_rc >> ((int64_t)8)) & ((int64_t)0xFF));
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_os_host_os(void) {
    lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)"macos"), ((int64_t)5));
    return _lin_ret;
}

lin_T_RtString lin_os_host_arch(void) {
    lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)"x86_64"), ((int64_t)6));
    return _lin_ret;
}

void lin_bench_run(char * v_name, lin_CF_CFunc_Fn__Unit v_fn) {
    {
        (v_fn)();
        int64_t v_iters = ((int64_t)1);
        int64_t v_elapsed = ((int64_t)0);
        while (true) {
            int64_t v_t0 = lin_os_now_nanos();
            int64_t v_i = ((int64_t)0);
            while ((v_i < v_iters)) {
                (v_fn)();
                v_i += ((int64_t)1);
            }
            v_elapsed = (lin_os_now_nanos() - v_t0);
            if (((v_elapsed >= ((int64_t)200000000)) || (v_iters >= ((int64_t)100000000)))) {
                break;
            }
            v_iters *= ((int64_t)2);
        }
        if ((v_elapsed <= ((int64_t)0))) {
            v_elapsed = ((int64_t)1);
        }
        int64_t v_nsPerOp = ((v_elapsed) / (v_iters));
        printf(((char *)"BENCH %-32s %10lld ops %10lld ns/op\n"), v_name, ((long long)(v_iters)), ((long long)(v_nsPerOp)));
        fflush(((void *)NULL));
    }
}

void lin_bench_iter(lin_T_RtString v_name, int64_t v_bytesPerOp, lin_CF_CFunc_Fn_RawPtr__CVoid__Unit v_fn, void * v_env) {
    {
        (v_fn)(v_env);
        int64_t v_iters = ((int64_t)1);
        int64_t v_elapsed = ((int64_t)0);
        while (true) {
            int64_t v_t0 = lin_os_now_nanos();
            int64_t v_i = ((int64_t)0);
            while ((v_i < v_iters)) {
                (v_fn)(v_env);
                v_i += ((int64_t)1);
            }
            v_elapsed = (lin_os_now_nanos() - v_t0);
            if (((v_elapsed >= ((int64_t)200000000)) || (v_iters >= ((int64_t)100000000)))) {
                break;
            }
            v_iters *= ((int64_t)2);
        }
        if ((v_elapsed <= ((int64_t)0))) {
            v_elapsed = ((int64_t)1);
        }
        int64_t v_nsPerOp = ((v_elapsed) / (v_iters));
        int _lin_b1 = {0};
        if (((v_name).f_len > ((int64_t)0))) {
            _lin_b1 = ((int)((v_name).f_len));
        } else {
            _lin_b1 = ((int)(((int64_t)0)));
        }
        int v_nLen = _lin_b1;
        char * _lin_b2 = {0};
        if ((!((((v_name).f_data) == NULL)))) {
            _lin_b2 = (v_name).f_data;
        } else {
            _lin_b2 = ((char *)"");
        }
        char * v_nPtr = _lin_b2;
        if ((v_bytesPerOp > ((int64_t)0))) {
            double v_mbPerSec = (((((double)(v_bytesPerOp)) * ((double)(v_iters))) * ((double)1000000000.0)) / (((double)1048576.0) * ((double)(v_elapsed))));
            printf(((char *)"BENCH %-32.*s %10lld ops %10lld ns/op %8.1f MB/s\n"), v_nLen, v_nPtr, ((long long)(v_iters)), ((long long)(v_nsPerOp)), v_mbPerSec);
        } else {
            printf(((char *)"BENCH %-32.*s %10lld ops %10lld ns/op\n"), v_nLen, v_nPtr, ((long long)(v_iters)), ((long long)(v_nsPerOp)));
        }
        fflush(((void *)NULL));
    }
}

void * lin_plat_mutex_create(void) {
    void * _lin_b1 = {0};
    {
        void * v_m = calloc(((size_t)(((int64_t)1))), ((size_t)(((int64_t)64))));
        if ((!(((v_m) == NULL)))) {
            pthread_mutex_init(v_m, ((void *)NULL));
        }
        _lin_b1 = v_m;
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_plat_mutex_lock(void * v_m) {
    {
        if ((!(((v_m) == NULL)))) {
            pthread_mutex_lock(v_m);
        }
    }
}

void lin_plat_mutex_unlock(void * v_m) {
    {
        if ((!(((v_m) == NULL)))) {
            pthread_mutex_unlock(v_m);
        }
    }
}

void * lin_plat_chan_create(void) {
    void * _lin_b1 = {0};
    {
        lin_T_RtUnixChanSync * v_s = ((lin_T_RtUnixChanSync *)(calloc(((size_t)(((int64_t)1))), ((size_t)(((int64_t)sizeof(lin_T_RtUnixChanSync)))))));
        if ((!(((v_s) == NULL)))) {
            pthread_mutex_init(((void *)((&((v_s)->f_mu)))), ((void *)NULL));
            pthread_cond_init(((void *)((&((v_s)->f_notEmpty)))), ((void *)NULL));
            pthread_cond_init(((void *)((&((v_s)->f_notFull)))), ((void *)NULL));
        }
        _lin_b1 = ((void *)(v_s));
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_plat_chan_lock(void * v_s) {
    {
        lin_T_RtUnixChanSync * v_p = ((lin_T_RtUnixChanSync *)(v_s));
        pthread_mutex_lock(((void *)((&((v_p)->f_mu)))));
    }
}

void lin_plat_chan_unlock(void * v_s) {
    {
        lin_T_RtUnixChanSync * v_p = ((lin_T_RtUnixChanSync *)(v_s));
        pthread_mutex_unlock(((void *)((&((v_p)->f_mu)))));
    }
}

void lin_plat_chan_wait_not_empty(void * v_s) {
    {
        lin_T_RtUnixChanSync * v_p = ((lin_T_RtUnixChanSync *)(v_s));
        pthread_cond_wait(((void *)((&((v_p)->f_notEmpty)))), ((void *)((&((v_p)->f_mu)))));
    }
}

void lin_plat_chan_wait_not_full(void * v_s) {
    {
        lin_T_RtUnixChanSync * v_p = ((lin_T_RtUnixChanSync *)(v_s));
        pthread_cond_wait(((void *)((&((v_p)->f_notFull)))), ((void *)((&((v_p)->f_mu)))));
    }
}

void lin_plat_chan_signal_not_empty(void * v_s) {
    {
        lin_T_RtUnixChanSync * v_p = ((lin_T_RtUnixChanSync *)(v_s));
        pthread_cond_signal(((void *)((&((v_p)->f_notEmpty)))));
    }
}

void lin_plat_chan_signal_not_full(void * v_s) {
    {
        lin_T_RtUnixChanSync * v_p = ((lin_T_RtUnixChanSync *)(v_s));
        pthread_cond_signal(((void *)((&((v_p)->f_notFull)))));
    }
}

void lin_plat_chan_broadcast_all(void * v_s) {
    {
        lin_T_RtUnixChanSync * v_p = ((lin_T_RtUnixChanSync *)(v_s));
        pthread_cond_broadcast(((void *)((&((v_p)->f_notEmpty)))));
        pthread_cond_broadcast(((void *)((&((v_p)->f_notFull)))));
    }
}

void * lin_plat_cond_create(void) {
    void * _lin_b1 = {0};
    {
        void * v_c = calloc(((size_t)(((int64_t)1))), ((size_t)(((int64_t)64))));
        if ((!(((v_c) == NULL)))) {
            pthread_cond_init(v_c, ((void *)NULL));
        }
        _lin_b1 = v_c;
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_plat_cond_wait(void * v_c, void * v_lock) {
    {
        if (((!(((v_c) == NULL))) && (!(((v_lock) == NULL))))) {
            pthread_cond_wait(v_c, v_lock);
        }
    }
}

void lin_plat_cond_signal(void * v_c) {
    {
        if ((!(((v_c) == NULL)))) {
            pthread_cond_signal(v_c);
        }
    }
}

void * lin_plat_thread_spawn(void * v_taskPtr) {
    void * _lin_b1 = {0};
    {
        void * v_tid = ((void *)NULL);
        int v_rc = pthread_create((&(v_tid)), ((void *)NULL), ((lin_CF_CFunc_Fn_RawPtr__CVoid__RawPtr__CVoid)lin_fn_UnixThreadEntry), v_taskPtr);
        if ((v_rc != ((int)(((int64_t)0))))) {
            void * _lin_ret = ((void *)NULL);
            return _lin_ret;
        }
        _lin_b1 = v_tid;
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_plat_thread_join(void * v_handle) {
    {
        if ((!(((v_handle) == NULL)))) {
            pthread_join(v_handle, ((void * *)NULL));
        }
    }
}

lin_T_RtString lin_str_concat(lin_T_RtString v_a, lin_T_RtString v_b) {
    lin_T_RtString _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        int64_t v_total = ((v_a).f_len + (v_b).f_len);
        char * v_buf = lin_fn_GcAllocRawBytes((v_total + ((int64_t)1)));
        if (((v_a).f_len > ((int64_t)0))) {
            memcpy(((void *)(v_buf)), ((void *)((v_a).f_data)), ((size_t)((v_a).f_len)));
        }
        if (((v_b).f_len > ((int64_t)0))) {
            memcpy(((void *)(((v_buf) + ((v_a).f_len)))), ((void *)((v_b).f_data)), ((size_t)((v_b).f_len)));
        }
        ((v_buf)[v_total]) = ((char)(((int64_t)0)));
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = lin_fn_RtStrHeap(v_buf, v_total);
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

uint8_t lin_str_byte_at(lin_T_RtString v_s, int64_t v_idx) {
    uint8_t _lin_b1 = {0};
    {
        if (((v_idx < ((int64_t)0)) || (v_idx >= (v_s).f_len))) {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            int v_n = snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"string index %lld out of bounds (len %lld)"), ((long long)(v_idx)), ((long long)((v_s).f_len)));
            lin_panic(lin_fn_RtStrLit(v_p, ((int64_t)(v_n))));
        }
        _lin_b1 = ((((uint8_t *)((v_s).f_data)))[v_idx]);
    }
    uint8_t _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_str_slice(lin_T_RtString v_s, int64_t v_startIn, int64_t v_endIn) {
    int64_t v_start = v_startIn;
    int64_t v_end = v_endIn;
    if ((v_start < ((int64_t)0))) {
        v_start = ((int64_t)0);
    }
    if ((v_end > (v_s).f_len)) {
        v_end = (v_s).f_len;
    }
    if ((v_start > v_end)) {
        v_start = v_end;
    }
    int64_t v_n = (v_end - v_start);
    if ((v_n == ((int64_t)0))) {
        lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
        return _lin_ret;
    }
    lin_T_RtString _lin_b1 = {0};
    {
        if (((v_s).f_heap == ((uint8_t)(((int64_t)0))))) {
            lin_T_RtString _lin_ret = lin_fn_RtStrLit((((v_s).f_data) + (v_start)), v_n);
            return _lin_ret;
        }
        char * v_buf = lin_fn_GcAllocRawBytes((v_n + ((int64_t)1)));
        memcpy(((void *)(v_buf)), ((void *)((((v_s).f_data) + (v_start)))), ((size_t)(v_n)));
        ((v_buf)[v_n]) = ((char)(((int64_t)0)));
        _lin_b1 = lin_fn_RtStrHeap(v_buf, v_n);
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_str_contains(lin_T_RtString v_s, lin_T_RtString v_sub) {
    if (((v_sub).f_len == ((int64_t)0))) {
        bool _lin_ret = true;
        return _lin_ret;
    }
    if (((v_sub).f_len > (v_s).f_len)) {
        bool _lin_ret = false;
        return _lin_ret;
    }
    bool _lin_b1 = {0};
    {
        int64_t v_i = ((int64_t)0);
        while ((v_i <= ((v_s).f_len - (v_sub).f_len))) {
            if ((memcmp(((void *)((((v_s).f_data) + (v_i)))), ((void *)((v_sub).f_data)), ((size_t)((v_sub).f_len))) == ((int)(((int64_t)0))))) {
                bool _lin_ret = true;
                return _lin_ret;
            }
            v_i += ((int64_t)1);
        }
        _lin_b1 = false;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_i64_to_str(int64_t v_n) {
    lin_T_RtString _lin_b1 = {0};
    {
        lin_Arr_CChar_32 v_tmp = ((lin_Arr_CChar_32){0});
        char * v_p = ((char *)((v_tmp).data));
        int64_t v_len = ((int64_t)(snprintf(v_p, ((size_t)(((int64_t)32))), ((char *)"%lld"), ((long long)(v_n)))));
        char * v_buf = lin_fn_GcAllocRawBytes((v_len + ((int64_t)1)));
        memcpy(((void *)(v_buf)), ((void *)(v_p)), ((size_t)((v_len + ((int64_t)1)))));
        _lin_b1 = lin_fn_RtStrHeap(v_buf, v_len);
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

void * lin_raw_alloc(int64_t v_bytes) {
    int64_t _lin_b1 = {0};
    if ((v_bytes <= ((int64_t)0))) {
        _lin_b1 = ((int64_t)1);
    } else {
        _lin_b1 = v_bytes;
    }
    int64_t v_sz = _lin_b1;
    void * _lin_ret = calloc(((size_t)(((int64_t)1))), ((size_t)(v_sz)));
    return _lin_ret;
}

void lin_raw_free(void * v_ptr) {
    free(v_ptr);
}

uint8_t * lin_str_as_raw_ptr(lin_T_RtString v_s) {
    uint8_t * _lin_ret = ((uint8_t *)((v_s).f_data));
    return _lin_ret;
}

uint8_t * lin_str_to_cstr(lin_T_RtString v_s) {
    int64_t _lin_b1 = {0};
    if (((v_s).f_len > ((int64_t)0))) {
        _lin_b1 = (v_s).f_len;
    } else {
        _lin_b1 = ((int64_t)0);
    }
    int64_t v_n = _lin_b1;
    uint8_t * _lin_b2 = {0};
    {
        uint8_t * v_buf = ((uint8_t *)(calloc(((size_t)(((int64_t)1))), ((size_t)((v_n + ((int64_t)1)))))));
        if (((v_buf) == NULL)) {
            char * v_msg = ((char *)"lin runtime: out of memory in ToCString\n");
            lin_plat_write_stderr(v_msg, ((int64_t)(strlen(v_msg))), false);
            abort();
        }
        if (((v_n > ((int64_t)0)) && (!((((v_s).f_data) == NULL))))) {
            memcpy(((void *)(v_buf)), ((void *)((v_s).f_data)), ((size_t)(v_n)));
        }
        ((v_buf)[v_n]) = ((uint8_t)(((int64_t)0)));
        _lin_b2 = v_buf;
    }
    uint8_t * _lin_ret = _lin_b2;
    return _lin_ret;
}

lin_T_RtString lin_str_from_cstr(uint8_t * v_p) {
    if (((v_p) == NULL)) {
        lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
        return _lin_ret;
    }
    lin_T_RtString _lin_b1 = {0};
    {
        int64_t v_len = ((int64_t)(strlen(((char *)(v_p)))));
        _lin_b1 = lin_str_from_bytes(v_p, v_len);
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_str_from_bytes(uint8_t * v_p, int64_t v_len) {
    if ((((v_p) == NULL) || (v_len <= ((int64_t)0)))) {
        lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
        return _lin_ret;
    }
    lin_T_RtString _lin_b1 = {0};
    {
        char * v_buf = lin_fn_GcAllocRawBytes((v_len + ((int64_t)1)));
        memcpy(((void *)(v_buf)), ((void *)(v_p)), ((size_t)(v_len)));
        ((v_buf)[v_len]) = ((char)(((int64_t)0)));
        _lin_b1 = lin_fn_RtStrHeap(v_buf, v_len);
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtStringBuilder * lin_sb_new(void) {
    lin_T_RtStringBuilder * _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtStringBuilder * v_sb = ((lin_T_RtStringBuilder *)(lin_fn_GcAllocRaw((&(lin_g_gSbDesc)), ((size_t)(((int64_t)sizeof(lin_T_RtStringBuilder)))))));
        int64_t v_cap = ((int64_t)32);
        char * v_data = lin_fn_GcAllocRawBytes(v_cap);
        (*(v_sb)) = ((lin_T_RtStringBuilder){ .f_data = v_data, .f_len = ((int64_t)0), .f_cap = v_cap });
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = v_sb;
    }
    lin_T_RtStringBuilder * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_sb_append(lin_T_RtStringBuilder * v_sbPtr, lin_T_RtString v_s) {
    if (((v_s).f_len <= ((int64_t)0))) {
        return;
    }
    {
        lin_fn_SbGrow(v_sbPtr, (v_s).f_len);
        lin_T_RtStringBuilder v_sb = (*(v_sbPtr));
        memcpy(((void *)((((v_sb).f_data) + ((v_sb).f_len)))), ((void *)((v_s).f_data)), ((size_t)((v_s).f_len)));
        (v_sb).f_len += (v_s).f_len;
        (*(v_sbPtr)) = v_sb;
    }
}

void lin_sb_append_i64(lin_T_RtStringBuilder * v_sbPtr, int64_t v_n) {
    {
        lin_Arr_CChar_32 v_tmp = ((lin_Arr_CChar_32){0});
        char * v_p = ((char *)((v_tmp).data));
        int64_t v_len = ((int64_t)(snprintf(v_p, ((size_t)(((int64_t)32))), ((char *)"%lld"), ((long long)(v_n)))));
        lin_fn_SbAppendCstrLen(v_sbPtr, v_p, v_len);
    }
}

void lin_sb_append_u64(lin_T_RtStringBuilder * v_sbPtr, uint64_t v_n) {
    {
        lin_Arr_CChar_32 v_tmp = ((lin_Arr_CChar_32){0});
        char * v_p = ((char *)((v_tmp).data));
        int64_t v_len = ((int64_t)(snprintf(v_p, ((size_t)(((int64_t)32))), ((char *)"%llu"), ((unsigned long long)(v_n)))));
        lin_fn_SbAppendCstrLen(v_sbPtr, v_p, v_len);
    }
}

void lin_sb_append_f64(lin_T_RtStringBuilder * v_sbPtr, double v_v) {
    {
        lin_Arr_CChar_64 v_tmp = ((lin_Arr_CChar_64){0});
        char * v_p = ((char *)((v_tmp).data));
        int64_t v_len = ((int64_t)(snprintf(v_p, ((size_t)(((int64_t)64))), ((char *)"%.15g"), v_v)));
        lin_fn_SbAppendCstrLen(v_sbPtr, v_p, v_len);
    }
}

void lin_sb_append_bool(lin_T_RtStringBuilder * v_sbPtr, bool v_b) {
    if (v_b) {
        lin_fn_SbAppendCstrLen(v_sbPtr, ((char *)"true"), ((int64_t)4));
    } else {
        lin_fn_SbAppendCstrLen(v_sbPtr, ((char *)"false"), ((int64_t)5));
    }
}

void lin_sb_append_char(lin_T_RtStringBuilder * v_sbPtr, uint32_t v_c) {
    {
        lin_fn_SbGrow(v_sbPtr, ((int64_t)1));
        lin_T_RtStringBuilder v_sb = (*(v_sbPtr));
        (((v_sb).f_data)[(v_sb).f_len]) = ((char)(((uint8_t)(v_c))));
        (v_sb).f_len += ((int64_t)1);
        (*(v_sbPtr)) = v_sb;
    }
}

void lin_sb_append_rune(lin_T_RtStringBuilder * v_sbPtr, uint32_t v_cp) {
    {
        lin_Arr_CChar_4 v_buf = ((lin_Arr_CChar_4){0});
        char * v_p = ((char *)((v_buf).data));
        uint64_t v_v = ((uint64_t)(v_cp));
        int64_t v_len = ((int64_t)0);
        if ((v_v <= ((uint64_t)0x7FULL))) {
            (*(v_p)) = ((char)(((uint8_t)(v_v))));
            v_len = ((int64_t)1);
        } else {
            if ((v_v <= ((uint64_t)0x7FFULL))) {
                ((v_p)[((int64_t)0)]) = ((char)(((uint8_t)((((uint64_t)0xC0ULL) | (v_v >> ((int64_t)6)))))));
                ((v_p)[((int64_t)1)]) = ((char)(((uint8_t)((((uint64_t)0x80ULL) | (v_v & ((uint64_t)0x3FULL)))))));
                v_len = ((int64_t)2);
            } else {
                if ((v_v <= ((uint64_t)0xFFFFULL))) {
                    ((v_p)[((int64_t)0)]) = ((char)(((uint8_t)((((uint64_t)0xE0ULL) | (v_v >> ((int64_t)12)))))));
                    ((v_p)[((int64_t)1)]) = ((char)(((uint8_t)((((uint64_t)0x80ULL) | ((v_v >> ((int64_t)6)) & ((uint64_t)0x3FULL)))))));
                    ((v_p)[((int64_t)2)]) = ((char)(((uint8_t)((((uint64_t)0x80ULL) | (v_v & ((uint64_t)0x3FULL)))))));
                    v_len = ((int64_t)3);
                } else {
                    if ((v_v <= ((uint64_t)0x10FFFFULL))) {
                        ((v_p)[((int64_t)0)]) = ((char)(((uint8_t)((((uint64_t)0xF0ULL) | (v_v >> ((int64_t)18)))))));
                        ((v_p)[((int64_t)1)]) = ((char)(((uint8_t)((((uint64_t)0x80ULL) | ((v_v >> ((int64_t)12)) & ((uint64_t)0x3FULL)))))));
                        ((v_p)[((int64_t)2)]) = ((char)(((uint8_t)((((uint64_t)0x80ULL) | ((v_v >> ((int64_t)6)) & ((uint64_t)0x3FULL)))))));
                        ((v_p)[((int64_t)3)]) = ((char)(((uint8_t)((((uint64_t)0x80ULL) | (v_v & ((uint64_t)0x3FULL)))))));
                        v_len = ((int64_t)4);
                    } else {
                        (*(v_p)) = ((char)(((int64_t)63)));
                        v_len = ((int64_t)1);
                    }
                }
            }
        }
        lin_fn_SbAppendCstrLen(v_sbPtr, v_p, v_len);
    }
}

int64_t lin_sb_len(lin_T_RtStringBuilder * v_sbPtr) {
    int64_t _lin_ret = (v_sbPtr)->f_len;
    return _lin_ret;
}

lin_T_RtString lin_sb_build(lin_T_RtStringBuilder * v_sbPtr) {
    lin_T_RtString _lin_b1 = {0};
    {
        lin_T_RtStringBuilder v_sb = (*(v_sbPtr));
        char * v_buf = lin_fn_GcAllocRawBytes(((v_sb).f_len + ((int64_t)1)));
        if (((v_sb).f_len > ((int64_t)0))) {
            memcpy(((void *)(v_buf)), ((void *)((v_sb).f_data)), ((size_t)((v_sb).f_len)));
        }
        ((v_buf)[(v_sb).f_len]) = ((char)(((int64_t)0)));
        _lin_b1 = lin_fn_RtStrHeap(v_buf, (v_sb).f_len);
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_print_i64(int64_t v_v, bool v_nl) {
    {
        if (v_nl) {
            printf(((char *)"%lld\n"), ((long long)(v_v)));
        } else {
            printf(((char *)"%lld"), ((long long)(v_v)));
        }
    }
}

void lin_print_u64(uint64_t v_v, bool v_nl) {
    {
        if (v_nl) {
            printf(((char *)"%llu\n"), ((unsigned long long)(v_v)));
        } else {
            printf(((char *)"%llu"), ((unsigned long long)(v_v)));
        }
    }
}

void lin_print_f64(double v_v, bool v_nl) {
    {
        if (v_nl) {
            printf(((char *)"%g\n"), v_v);
        } else {
            printf(((char *)"%g"), v_v);
        }
    }
}

void lin_print_bool(bool v_v, bool v_nl) {
    {
        if (v_v) {
            lin_plat_write_stdout(((char *)"true"), ((int64_t)4), v_nl);
        } else {
            lin_plat_write_stdout(((char *)"false"), ((int64_t)5), v_nl);
        }
    }
}

void lin_print_char(uint32_t v_v, bool v_nl) {
    {
        if ((((int64_t)(v_v)) < ((int64_t)0x80))) {
            if (v_nl) {
                printf(((char *)"%c\n"), ((int)(v_v)));
            } else {
                printf(((char *)"%c"), ((int)(v_v)));
            }
        } else {
            if (v_nl) {
                printf(((char *)"\\u{%X}\n"), ((unsigned int)(v_v)));
            } else {
                printf(((char *)"\\u{%X}"), ((unsigned int)(v_v)));
            }
        }
    }
}

void lin_print_str(lin_T_RtString v_s, bool v_nl) {
    lin_plat_write_stdout((v_s).f_data, (v_s).f_len, v_nl);
}

lin_T_RtMutex * lin_mutex_new_traced(size_t v_valSizeIn, void * v_initVal, int v_valKind, lin_T_RtTypeDesc * v_valDesc) {
    lin_T_RtMutex * _lin_b1 = {0};
    {
        size_t _lin_b2 = {0};
        if ((((int64_t)(v_valSizeIn)) > ((int64_t)0))) {
            _lin_b2 = v_valSizeIn;
        } else {
            _lin_b2 = ((size_t)(((int64_t)1)));
        }
        size_t v_vsz = _lin_b2;
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtMutex * v_mPtr = ((lin_T_RtMutex *)(lin_fn_GcAllocRaw((&(lin_g_gMutexDesc)), ((size_t)(((int64_t)sizeof(lin_T_RtMutex)))))));
        void * v_valBuf = lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), v_vsz);
        if ((!(((v_initVal) == NULL)))) {
            memcpy(v_valBuf, v_initVal, v_vsz);
        }
        void * v_osLock = lin_plat_mutex_create();
        (*(v_mPtr)) = ((lin_T_RtMutex){ .f_val = v_valBuf, .f_valSize = v_vsz, .f_valKind = v_valKind, .f_valDesc = v_valDesc, .f_osLock = v_osLock });
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = v_mPtr;
    }
    lin_T_RtMutex * _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtMutex * lin_mutex_new(void) {
    lin_T_RtMutex * _lin_ret = lin_mutex_new_traced(((size_t)(((int64_t)1))), ((void *)NULL), lin_c_ELEM_RAW, ((lin_T_RtTypeDesc *)NULL));
    return _lin_ret;
}

void * lin_mutex_val_ptr(lin_T_RtMutex * v_mPtr) {
    void * _lin_ret = (v_mPtr)->f_val;
    return _lin_ret;
}

void lin_mutex_lock(lin_T_RtMutex * v_mPtr) {
    lin_plat_mutex_lock((v_mPtr)->f_osLock);
}

void lin_mutex_unlock(lin_T_RtMutex * v_mPtr) {
    lin_plat_mutex_unlock((v_mPtr)->f_osLock);
}

lin_T_RtChannel * lin_chan_new_traced(size_t v_elemSizeIn, int64_t v_capIn, int v_elemKind, lin_T_RtTypeDesc * v_elemDesc) {
    int64_t _lin_b1 = {0};
    if ((v_capIn <= ((int64_t)0))) {
        _lin_b1 = ((int64_t)1);
    } else {
        _lin_b1 = v_capIn;
    }
    int64_t v_cap = _lin_b1;
    size_t _lin_b2 = {0};
    if ((((int64_t)(v_elemSizeIn)) <= ((int64_t)0))) {
        _lin_b2 = ((size_t)(((int64_t)1)));
    } else {
        _lin_b2 = v_elemSizeIn;
    }
    size_t v_esz = _lin_b2;
    lin_T_RtChannel * _lin_b3 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtChannel * v_chPtr = ((lin_T_RtChannel *)(lin_fn_GcAllocRaw((&(lin_g_gChanDesc)), ((size_t)(((int64_t)sizeof(lin_T_RtChannel)))))));
        uint8_t * v_buf = ((uint8_t *)(lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)((((int64_t)(v_esz)) * v_cap))))));
        void * v_osSync = lin_plat_chan_create();
        (*(v_chPtr)) = ((lin_T_RtChannel){ .f_buf = v_buf, .f_cap = v_cap, .f_head = ((int64_t)0), .f_count = ((int64_t)0), .f_elemSize = v_esz, .f_elemKind = v_elemKind, .f_elemDesc = v_elemDesc, .f_closed = false, .f_osSync = v_osSync, .f_waiters = ((lin_T_RtChanWaitNode *)NULL) });
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b3 = v_chPtr;
    }
    lin_T_RtChannel * _lin_ret = _lin_b3;
    return _lin_ret;
}

bool lin_chan_send_res(lin_T_RtChannel * v_chPtr, void * v_val) {
    bool _lin_b1 = {0};
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        while (((!((v_chPtr)->f_closed)) && ((v_chPtr)->f_count >= (v_chPtr)->f_cap))) {
            lin_plat_chan_wait_not_full(v_osSync);
        }
        lin_T_RtChannel v_ch = (*(v_chPtr));
        if ((v_ch).f_closed) {
            lin_plat_chan_unlock(v_osSync);
            bool _lin_ret = false;
            return _lin_ret;
        }
        int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
        int64_t v_tail = ((((v_ch).f_head + (v_ch).f_count)) % ((v_ch).f_cap));
        memcpy(((void *)((((v_ch).f_buf) + ((v_esz * v_tail))))), v_val, (v_ch).f_elemSize);
        (v_ch).f_count += ((int64_t)1);
        (*(v_chPtr)) = v_ch;
        lin_plat_chan_signal_not_empty(v_osSync);
        lin_fn_NotifyChanWaiters(v_chPtr);
        lin_plat_chan_unlock(v_osSync);
        _lin_b1 = true;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

int lin_chan_try_send(lin_T_RtChannel * v_chPtr, void * v_val) {
    int _lin_b1 = {0};
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        lin_T_RtChannel v_ch = (*(v_chPtr));
        if ((v_ch).f_closed) {
            lin_plat_chan_unlock(v_osSync);
            int _lin_ret = ((int)(((int64_t)2)));
            return _lin_ret;
        }
        if (((v_ch).f_count >= (v_ch).f_cap)) {
            lin_plat_chan_unlock(v_osSync);
            int _lin_ret = ((int)(((int64_t)1)));
            return _lin_ret;
        }
        int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
        int64_t v_tail = ((((v_ch).f_head + (v_ch).f_count)) % ((v_ch).f_cap));
        memcpy(((void *)((((v_ch).f_buf) + ((v_esz * v_tail))))), v_val, (v_ch).f_elemSize);
        (v_ch).f_count += ((int64_t)1);
        (*(v_chPtr)) = v_ch;
        lin_plat_chan_signal_not_empty(v_osSync);
        lin_fn_NotifyChanWaiters(v_chPtr);
        lin_plat_chan_unlock(v_osSync);
        _lin_b1 = ((int)(((int64_t)0)));
    }
    int _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_chan_recv(lin_T_RtChannel * v_chPtr, void * v_outVal) {
    bool _lin_b1 = {0};
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        while ((((v_chPtr)->f_count == ((int64_t)0)) && (!((v_chPtr)->f_closed)))) {
            lin_plat_chan_wait_not_empty(v_osSync);
        }
        lin_T_RtChannel v_ch = (*(v_chPtr));
        if (((v_ch).f_count == ((int64_t)0))) {
            memset(v_outVal, ((int)(((int64_t)0))), (v_ch).f_elemSize);
            lin_plat_chan_unlock(v_osSync);
            bool _lin_ret = false;
            return _lin_ret;
        }
        int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
        memcpy(v_outVal, ((void *)((((v_ch).f_buf) + ((v_esz * (v_ch).f_head))))), (v_ch).f_elemSize);
        (v_ch).f_head = ((((v_ch).f_head + ((int64_t)1))) % ((v_ch).f_cap));
        (v_ch).f_count -= ((int64_t)1);
        (*(v_chPtr)) = v_ch;
        lin_plat_chan_signal_not_full(v_osSync);
        lin_fn_NotifyChanWaiters(v_chPtr);
        lin_plat_chan_unlock(v_osSync);
        _lin_b1 = true;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

int lin_chan_try_recv(lin_T_RtChannel * v_chPtr, void * v_outVal) {
    int _lin_b1 = {0};
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        lin_T_RtChannel v_ch = (*(v_chPtr));
        if (((v_ch).f_count == ((int64_t)0))) {
            memset(v_outVal, ((int)(((int64_t)0))), (v_ch).f_elemSize);
            bool v_isCl = (v_ch).f_closed;
            lin_plat_chan_unlock(v_osSync);
            int _lin_b2 = {0};
            if (v_isCl) {
                _lin_b2 = ((int)(((int64_t)2)));
            } else {
                _lin_b2 = ((int)(((int64_t)1)));
            }
            int _lin_ret = _lin_b2;
            return _lin_ret;
        }
        int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
        memcpy(v_outVal, ((void *)((((v_ch).f_buf) + ((v_esz * (v_ch).f_head))))), (v_ch).f_elemSize);
        (v_ch).f_head = ((((v_ch).f_head + ((int64_t)1))) % ((v_ch).f_cap));
        (v_ch).f_count -= ((int64_t)1);
        (*(v_chPtr)) = v_ch;
        lin_plat_chan_signal_not_full(v_osSync);
        lin_fn_NotifyChanWaiters(v_chPtr);
        lin_plat_chan_unlock(v_osSync);
        _lin_b1 = ((int)(((int64_t)0)));
    }
    int _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_chan_close(lin_T_RtChannel * v_chPtr) {
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        if ((!((v_chPtr)->f_closed))) {
            (v_chPtr)->f_closed = true;
            lin_plat_chan_broadcast_all(v_osSync);
            lin_fn_NotifyChanWaiters(v_chPtr);
        }
        lin_plat_chan_unlock(v_osSync);
    }
}

int64_t lin_chan_len(lin_T_RtChannel * v_chPtr) {
    int64_t _lin_b1 = {0};
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        int64_t v_n = (v_chPtr)->f_count;
        lin_plat_chan_unlock(v_osSync);
        _lin_b1 = v_n;
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

int64_t lin_chan_cap(lin_T_RtChannel * v_chPtr) {
    int64_t _lin_b1 = {0};
    {
        _lin_b1 = (v_chPtr)->f_cap;
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_chan_is_closed(lin_T_RtChannel * v_chPtr) {
    bool _lin_b1 = {0};
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        bool v_c = (v_chPtr)->f_closed;
        lin_plat_chan_unlock(v_osSync);
        _lin_b1 = v_c;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

int64_t lin_chan_select(lin_T_RtSelectCase * v_casesPtr, int64_t v_count, bool v_hasDefault, bool * v_outOk) {
    int64_t _lin_b1 = {0};
    {
        if (((v_count <= ((int64_t)0)) || ((v_casesPtr) == NULL))) {
            if ((!(((v_outOk) == NULL)))) {
                (*(v_outOk)) = false;
            }
            if (v_hasDefault) {
                int64_t _lin_ret = (-((int64_t)1));
                return _lin_ret;
            }
            lin_T_RtSelectSignal * v_sig = lin_fn_EnsureSelectSignal();
            lin_plat_mutex_lock((v_sig)->f_lock);
            (v_sig)->f_notified = false;
            while ((!((v_sig)->f_notified))) {
                lin_plat_cond_wait((v_sig)->f_cond, (v_sig)->f_lock);
            }
            lin_plat_mutex_unlock((v_sig)->f_lock);
            int64_t _lin_ret = (-((int64_t)1));
            return _lin_ret;
        }
        if ((v_count <= ((int64_t)64))) {
            lin_Arr_RawPtr__RtChannel_64 v_uniqBuf = ((lin_Arr_RawPtr__RtChannel_64){0});
            lin_Arr_RtChanWaitNode_64 v_waitBuf = ((lin_Arr_RtChanWaitNode_64){0});
            int64_t _lin_ret = lin_fn_SelectRunWithBufs(v_casesPtr, v_count, v_hasDefault, v_outOk, ((lin_T_RtChannel * *)((v_uniqBuf).data)), ((lin_T_RtChanWaitNode *)((v_waitBuf).data)));
            return _lin_ret;
        }
        lin_T_RtChannel * * v_uniqHeap = ((lin_T_RtChannel * *)(calloc(((size_t)(v_count)), ((size_t)(((int64_t)sizeof(lin_T_RtChannel *)))))));
        lin_T_RtChanWaitNode * v_waitHeap = ((lin_T_RtChanWaitNode *)(calloc(((size_t)(v_count)), ((size_t)(((int64_t)sizeof(lin_T_RtChanWaitNode)))))));
        int64_t v_res = lin_fn_SelectRunWithBufs(v_casesPtr, v_count, v_hasDefault, v_outOk, v_uniqHeap, v_waitHeap);
        free(((void *)(v_uniqHeap)));
        free(((void *)(v_waitHeap)));
        _lin_b1 = v_res;
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_rt_task_run_and_cleanup(void * v_rawTask) {
    {
        lin_T_RtTask * v_tPtr = ((lin_T_RtTask *)(v_rawTask));
        lin_gc_top_frame = ((lin_T_RtGcRootFrame *)NULL);
        lin_fn_DeferResetThread();
        lin_g_gGcInhibit = ((int)(((int64_t)0)));
        lin_T_RtString v_errMsg = lin_fn_RtStrLit(((char *)NULL), ((int64_t)0));
        bool v_ok = lin_recover_run(((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_LinTaskRecoverTramp), v_rawTask, (&(v_errMsg)));
        if ((!(v_ok))) {
            (v_tPtr)->f_panicked = true;
            (v_tPtr)->f_panicMsg = v_errMsg;
        }
        lin_fn_DeferCleanupThread();
        lin_plat_gc_lock();
        lin_g_gActiveThreads -= ((int)(((int64_t)1)));
        lin_plat_gc_unlock();
    }
}

lin_T_RtTask * lin_task_spawn_traced(lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Unit v_fn, void * v_env, size_t v_resSizeIn, int v_resKind, lin_T_RtTypeDesc * v_resDesc) {
    lin_T_RtTask * _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtTask * v_tPtr = ((lin_T_RtTask *)(lin_fn_GcAllocRaw((&(lin_g_gTaskDesc)), ((size_t)(((int64_t)sizeof(lin_T_RtTask)))))));
        void * v_resPtr = ((void *)NULL);
        if ((((int64_t)(v_resSizeIn)) > ((int64_t)0))) {
            v_resPtr = lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), v_resSizeIn);
        }
        (*(v_tPtr)) = ((lin_T_RtTask){ .f_fn = v_fn, .f_env = v_env, .f_res = v_resPtr, .f_resSize = v_resSizeIn, .f_resKind = v_resKind, .f_resDesc = v_resDesc, .f_panicked = false, .f_panicMsg = lin_fn_RtStrLit(((char *)NULL), ((int64_t)0)), .f_joined = false, .f_osThread = ((void *)NULL) });
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        lin_plat_gc_lock();
        lin_g_gActiveThreads += ((int)(((int64_t)1)));
        lin_plat_gc_unlock();
        void * v_handle = lin_plat_thread_spawn(((void *)(v_tPtr)));
        if (((v_handle) == NULL)) {
            lin_plat_gc_lock();
            lin_g_gActiveThreads -= ((int)(((int64_t)1)));
            lin_plat_gc_unlock();
            char * v_msg = ((char *)"lin runtime: thread spawn failed\n");
            lin_plat_write_stderr(v_msg, ((int64_t)(strlen(v_msg))), false);
            exit(((int)(((int64_t)1))));
        }
        (v_tPtr)->f_osThread = v_handle;
        _lin_b1 = v_tPtr;
    }
    lin_T_RtTask * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_task_join_val(lin_T_RtTask * v_tPtr, void * v_outRes) {
    if (((v_tPtr) == NULL)) {
        return;
    }
    {
        if ((!((v_tPtr)->f_joined))) {
            void * v_handle = (v_tPtr)->f_osThread;
            (v_tPtr)->f_joined = true;
            (v_tPtr)->f_osThread = ((void *)NULL);
            lin_plat_thread_join(v_handle);
        }
        lin_T_RtTask v_t = (*(v_tPtr));
        if ((v_t).f_panicked) {
            lin_panic((v_t).f_panicMsg);
        }
        if ((((!(((v_outRes) == NULL))) && (!((((v_t).f_res) == NULL)))) && (((int64_t)((v_t).f_resSize)) > ((int64_t)0)))) {
            memcpy(v_outRes, (v_t).f_res, (v_t).f_resSize);
        }
    }
}

static void lin_fn_GcMarkPtr(void * v_payload) {
    {
        if (((v_payload) == NULL)) {
            return;
        }
        lin_T_RtGcHeader * v_hdrPtr = ((((lin_T_RtGcHeader *)(v_payload))) - (((int64_t)1)));
        lin_T_RtGcHeader v_hdr = (*(v_hdrPtr));
        if (((v_hdr).f_marked != ((uint8_t)(((int64_t)0))))) {
            return;
        }
        (v_hdr).f_marked = ((uint8_t)(((int64_t)1)));
        (*(v_hdrPtr)) = v_hdr;
        if ((((v_hdr).f_desc) == NULL)) {
            return;
        }
        lin_T_RtTypeDesc v_d = (*((v_hdr).f_desc));
        if ((!((((v_d).f_trace) == NULL)))) {
            ((v_d).f_trace)(v_payload);
        }
        uint8_t * v_base = ((uint8_t *)(v_payload));
        int64_t v_i = ((int64_t)0);
        int64_t v_pcnt = ((int64_t)((v_d).f_ptrCount));
        while ((v_i < v_pcnt)) {
            int64_t v_off = ((int64_t)((((v_d).f_ptrOffsets)[v_i])));
            void * v_child = ((void *)NULL);
            memcpy(((void *)((&(v_child)))), ((void *)(((v_base) + (v_off)))), ((size_t)(((int64_t)sizeof(void *)))));
            lin_fn_GcMarkPtr(v_child);
            v_i += ((int64_t)1);
        }
    }
}

static void lin_fn_GcMarkElem(uint8_t * v_elem, int v_kind, lin_T_RtTypeDesc * v_desc) {
    {
        if ((v_kind == lin_c_ELEM_PTR)) {
            void * v_child = ((void *)NULL);
            memcpy(((void *)((&(v_child)))), ((void *)(v_elem)), ((size_t)(((int64_t)sizeof(void *)))));
            lin_fn_GcMarkPtr(v_child);
        } else {
            if ((v_kind == lin_c_ELEM_STR)) {
                lin_T_RtString v_s = ((lin_T_RtString){ .f_data = ((char *)NULL), .f_len = ((int64_t)0), .f_heap = ((uint8_t)0) });
                memcpy(((void *)((&(v_s)))), ((void *)(v_elem)), ((size_t)(((int64_t)sizeof(lin_T_RtString)))));
                lin_gc_mark_str(v_s);
            } else {
                if (((v_kind == lin_c_ELEM_STRUCT) && (!(((v_desc) == NULL))))) {
                    lin_T_RtTypeDesc v_d = (*(v_desc));
                    if ((!((((v_d).f_trace) == NULL)))) {
                        ((v_d).f_trace)(((void *)(v_elem)));
                    }
                    int64_t v_i = ((int64_t)0);
                    int64_t v_pcnt = ((int64_t)((v_d).f_ptrCount));
                    while ((v_i < v_pcnt)) {
                        int64_t v_off = ((int64_t)((((v_d).f_ptrOffsets)[v_i])));
                        void * v_child = ((void *)NULL);
                        memcpy(((void *)((&(v_child)))), ((void *)(((v_elem) + (v_off)))), ((size_t)(((int64_t)sizeof(void *)))));
                        lin_fn_GcMarkPtr(v_child);
                        v_i += ((int64_t)1);
                    }
                }
            }
        }
    }
}

static void * lin_fn_GcAllocRaw(lin_T_RtTypeDesc * v_desc, size_t v_payloadSize) {
    void * _lin_b1 = {0};
    {
        bool v_needLock = (((int64_t)(lin_g_gActiveThreads)) != ((int64_t)0));
        if (v_needLock) {
            lin_plat_gc_lock();
        }
        int64_t v_psz = ((int64_t)(v_payloadSize));
        if (((((((int64_t)(lin_g_gGcLiveBytes)) + v_psz) >= ((int64_t)(lin_g_gGcThreshold))) && (((int64_t)(lin_g_gActiveThreads)) == ((int64_t)0))) && (((int64_t)(lin_g_gGcInhibit)) == ((int64_t)0)))) {
            lin_fn_GcCollectLocked();
        }
        size_t v_total = ((size_t)((((int64_t)sizeof(lin_T_RtGcHeader)) + v_psz)));
        lin_T_RtGcHeader * v_hdrPtr = ((lin_T_RtGcHeader *)(calloc(((size_t)(((int64_t)1))), v_total)));
        if (((v_hdrPtr) == NULL)) {
            if (v_needLock) {
                lin_plat_gc_unlock();
            }
            char * v_msg = ((char *)"lin runtime: out of memory\n");
            lin_plat_write_stderr(v_msg, ((int64_t)(strlen(v_msg))), false);
            abort();
        }
        (*(v_hdrPtr)) = ((lin_T_RtGcHeader){ .f_next = lin_g_gGcHead, .f_desc = v_desc, .f_marked = ((uint8_t)(((int64_t)0))) });
        lin_g_gGcHead = v_hdrPtr;
        lin_g_gGcLiveBytes = ((size_t)((((int64_t)(lin_g_gGcLiveBytes)) + v_psz)));
        lin_g_gGcLiveCount = ((size_t)((((int64_t)(lin_g_gGcLiveCount)) + ((int64_t)1))));
        if (v_needLock) {
            lin_plat_gc_unlock();
        }
        _lin_b1 = ((void *)(((v_hdrPtr) + (((int64_t)1)))));
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

static lin_T_RtString lin_fn_RtStrLit(char * v_p, int64_t v_len) {
    lin_T_RtString _lin_ret = ((lin_T_RtString){ .f_data = v_p, .f_len = v_len, .f_heap = ((uint8_t)0) });
    return _lin_ret;
}

static void lin_fn_MapAllocBuckets(lin_T_RtMap * v_mPtr, int64_t v_cap) {
    {
        (v_mPtr)->f_cap = v_cap;
        (v_mPtr)->f_states = ((uint8_t *)(lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)(v_cap)))));
        (v_mPtr)->f_keys = ((uint8_t *)(lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)((((int64_t)((v_mPtr)->f_keySize)) * v_cap))))));
        if ((((int64_t)((v_mPtr)->f_valSize)) > ((int64_t)0))) {
            (v_mPtr)->f_vals = ((uint8_t *)(lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)((((int64_t)((v_mPtr)->f_valSize)) * v_cap))))));
        } else {
            (v_mPtr)->f_vals = ((uint8_t *)NULL);
        }
    }
}

static void lin_fn_MapRehash(lin_T_RtMap * v_mPtr, int64_t v_newCap) {
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtMap v_m = (*(v_mPtr));
        uint8_t * v_oldStates = (v_m).f_states;
        uint8_t * v_oldKeys = (v_m).f_keys;
        uint8_t * v_oldVals = (v_m).f_vals;
        int64_t v_oldCap = (v_m).f_cap;
        int64_t v_ksz = ((int64_t)((v_m).f_keySize));
        int64_t v_vsz = ((int64_t)((v_m).f_valSize));
        lin_fn_MapAllocBuckets(v_mPtr, v_newCap);
        v_m = (*(v_mPtr));
        (v_m).f_len = ((int64_t)0);
        (*(v_mPtr)) = v_m;
        int64_t v_i = ((int64_t)0);
        while ((v_i < v_oldCap)) {
            if ((((v_oldStates)[v_i]) == ((uint8_t)(((int64_t)1))))) {
                void * v_k = ((void *)(((v_oldKeys) + ((v_ksz * v_i)))));
                void * _lin_b1 = {0};
                if ((v_vsz > ((int64_t)0))) {
                    _lin_b1 = ((void *)(((v_oldVals) + ((v_vsz * v_i)))));
                } else {
                    _lin_b1 = ((void *)NULL);
                }
                void * v_v = _lin_b1;
                lin_map_set(v_mPtr, v_k, v_v);
            }
            v_i += ((int64_t)1);
        }
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
    }
}

static int64_t lin_fn_MapFind(lin_T_RtMap * v_mPtr, void * v_key) {
    int64_t _lin_b1 = {0};
    {
        lin_T_RtMap v_m = (*(v_mPtr));
        uint64_t v_mask = ((uint64_t)(((v_m).f_cap - ((int64_t)1))));
        uint64_t v_idx = (((v_m).f_hash)(v_key) & v_mask);
        int64_t v_ksz = ((int64_t)((v_m).f_keySize));
        int64_t v_step = ((int64_t)0);
        while ((v_step < (v_m).f_cap)) {
            int64_t v_slot = ((int64_t)(((v_idx + ((uint64_t)(v_step))) & v_mask)));
            uint8_t v_st = (((v_m).f_states)[v_slot]);
            if ((v_st == ((uint8_t)(((int64_t)0))))) {
                int64_t _lin_ret = (-((int64_t)1));
                return _lin_ret;
            }
            if (((v_st == ((uint8_t)(((int64_t)1)))) && ((v_m).f_eq)(((void *)((((v_m).f_keys) + ((v_ksz * v_slot))))), v_key))) {
                int64_t _lin_ret = v_slot;
                return _lin_ret;
            }
            v_step += ((int64_t)1);
        }
        _lin_b1 = (-((int64_t)1));
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

static void lin_fn_GcCollectLocked(void) {
    {
        lin_T_RtGcRootFrame * v_fPtr = lin_gc_top_frame;
        while ((!(((v_fPtr) == NULL)))) {
            lin_T_RtGcRootFrame v_f = (*(v_fPtr));
            if (((!((((v_f).f_tracedFn) == NULL))) && (!((((v_f).f_tracedAddr) == NULL))))) {
                ((v_f).f_tracedFn)((v_f).f_tracedAddr);
            }
            int64_t v_i = ((int64_t)0);
            int64_t v_cnt = ((int64_t)((v_f).f_count));
            while ((v_i < v_cnt)) {
                void * * v_slotPtr = (((v_f).f_slots)[v_i]);
                if ((!(((v_slotPtr) == NULL)))) {
                    lin_fn_GcMarkPtr((*(v_slotPtr)));
                }
                v_i += ((int64_t)1);
            }
            v_fPtr = (v_f).f_prev;
        }
        lin_fn_DeferMarkGcEntries();
        lin_T_RtGcHeader * v_prev = ((lin_T_RtGcHeader *)NULL);
        lin_T_RtGcHeader * v_cur = lin_g_gGcHead;
        int64_t v_keptBytes = ((int64_t)0);
        int64_t v_keptCount = ((int64_t)0);
        while ((!(((v_cur) == NULL)))) {
            lin_T_RtGcHeader v_hdr = (*(v_cur));
            lin_T_RtGcHeader * v_nxt = (v_hdr).f_next;
            if (((v_hdr).f_marked == ((uint8_t)(((int64_t)0))))) {
                if (((v_prev) == NULL)) {
                    lin_g_gGcHead = v_nxt;
                } else {
                    (v_prev)->f_next = v_nxt;
                }
                free(((void *)(v_cur)));
            } else {
                (v_cur)->f_marked = ((uint8_t)(((int64_t)0)));
                if ((!((((v_hdr).f_desc) == NULL)))) {
                    v_keptBytes += ((int64_t)(((v_hdr).f_desc)->f_size));
                }
                v_keptCount += ((int64_t)1);
                v_prev = v_cur;
            }
            v_cur = v_nxt;
        }
        lin_g_gGcLiveBytes = ((size_t)(v_keptBytes));
        lin_g_gGcLiveCount = ((size_t)(v_keptCount));
        int64_t v_nextThreshold = (v_keptBytes * ((int64_t)2));
        if ((v_nextThreshold < (((int64_t)512) * ((int64_t)1024)))) {
            v_nextThreshold = (((int64_t)512) * ((int64_t)1024));
        }
        lin_g_gGcThreshold = ((size_t)(v_nextThreshold));
    }
}

static void lin_fn_DeferCleanupThread(void) {
    {
        uint8_t * v_inlinePtr = ((uint8_t *)((lin_g_gDeferInline).data));
        if (((!(((lin_g_gDeferBuf) == NULL))) && (((int64_t)(uintptr_t)(lin_g_gDeferBuf)) != ((int64_t)(uintptr_t)(v_inlinePtr))))) {
            free(((void *)(lin_g_gDeferBuf)));
        }
        lin_fn_DeferResetThread();
    }
}

static void lin_fn_TestFailCstr(char * v_msg) {
    lin_test_fail(lin_fn_RtStrLit(v_msg, ((int64_t)(strlen(v_msg)))));
}

static bool lin_fn_RtStrEq(lin_T_RtString v_a, lin_T_RtString v_b) {
    if (((v_a).f_len != (v_b).f_len)) {
        bool _lin_ret = false;
        return _lin_ret;
    }
    if ((((v_a).f_len == ((int64_t)0)) || (((int64_t)(uintptr_t)((v_a).f_data)) == ((int64_t)(uintptr_t)((v_b).f_data))))) {
        bool _lin_ret = true;
        return _lin_ret;
    }
    bool _lin_b1 = {0};
    {
        if (((v_a).f_len <= ((int64_t)32))) {
            uint8_t * v_pa = ((uint8_t *)((v_a).f_data));
            uint8_t * v_pb = ((uint8_t *)((v_b).f_data));
            int64_t v_i = ((int64_t)0);
            while ((v_i < (v_a).f_len)) {
                if ((((v_pa)[v_i]) != ((v_pb)[v_i]))) {
                    bool _lin_ret = false;
                    return _lin_ret;
                }
                v_i += ((int64_t)1);
            }
            bool _lin_ret = true;
            return _lin_ret;
        }
        _lin_b1 = (memcmp(((void *)((v_a).f_data)), ((void *)((v_b).f_data)), ((size_t)((v_a).f_len))) == ((int)0));
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

static char * lin_fn_GcAllocRawBytes(int64_t v_sz) {
    char * _lin_ret = ((char *)(lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)(v_sz)))));
    return _lin_ret;
}

static lin_T_RtString lin_fn_RtStrHeap(char * v_p, int64_t v_len) {
    lin_T_RtString _lin_ret = ((lin_T_RtString){ .f_data = v_p, .f_len = v_len, .f_heap = ((uint8_t)1) });
    return _lin_ret;
}

static void lin_fn_UnixInitGcMutex(void) {
    {
        pthread_mutex_init(((void *)(((uint64_t *)((lin_g_gUnixGcMutex).data)))), ((void *)NULL));
    }
}

static void lin_fn_UnixWriteFdRaw(int v_fd, char * v_data, int64_t v_len, bool v_nl) {
    {
        fflush(((void *)NULL));
        if (((!(((v_data) == NULL))) && (v_len > ((int64_t)0)))) {
            int64_t v_off = ((int64_t)0);
            while ((v_off < v_len)) {
                int64_t v_n = write(v_fd, ((void *)(((v_data) + (v_off)))), ((size_t)((v_len - v_off))));
                if ((v_n <= ((int64_t)0))) {
                    break;
                }
                v_off += v_n;
            }
        }
        if (v_nl) {
            uint8_t v_nlByte = ((uint8_t)(((int64_t)10)));
            write(v_fd, ((void *)((&(v_nlByte)))), ((size_t)(((int64_t)1))));
        }
    }
}

static bool lin_fn_PlatReadStdinByte(uint8_t * v_outByte) {
    bool _lin_b1 = {0};
    {
        int64_t v_got = read(((int)(((int64_t)0))), ((void *)(v_outByte)), ((size_t)(((int64_t)1))));
        _lin_b1 = (v_got == ((int64_t)1));
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

static int64_t lin_fn_PlatReadStdinExact(uint8_t * v_buf, int64_t v_n) {
    int64_t _lin_b1 = {0};
    {
        int64_t v_off = ((int64_t)0);
        while ((v_off < v_n)) {
            int64_t v_got = read(((int)(((int64_t)0))), ((void *)(((v_buf) + (v_off)))), ((size_t)((v_n - v_off))));
            if ((v_got <= ((int64_t)0))) {
                break;
            }
            v_off += v_got;
        }
        _lin_b1 = v_off;
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

static void lin_fn_PlatInitConsoleUtf8(void) {
}

static void lin_fn_ListPushRtString(lin_T_RtList * v_lPtr, lin_T_RtString v_s) {
    {
        lin_T_RtList v_l = (*(v_lPtr));
        lin_list_ensure(v_lPtr, ((v_l).f_len + ((int64_t)1)));
        v_l = (*(v_lPtr));
        lin_T_RtString * v_slot = ((((lin_T_RtString *)((v_l).f_data))) + ((v_l).f_len));
        (*(v_slot)) = v_s;
        (v_l).f_len += ((int64_t)1);
        (*(v_lPtr)) = v_l;
    }
}

static int64_t lin_fn_UnixDirentNameOff(void) {
    int64_t _lin_ret = ((int64_t)21);
    return _lin_ret;
}

static bool lin_fn_IsDotOrDotDot(char * v_name) {
    bool _lin_b1 = {0};
    {
        uint8_t v_c0 = ((uint8_t)(((v_name)[((int64_t)0)])));
        if ((v_c0 != ((uint8_t)46u))) {
            bool _lin_ret = false;
            return _lin_ret;
        }
        uint8_t v_c1 = ((uint8_t)(((v_name)[((int64_t)1)])));
        if ((v_c1 == ((uint8_t)(((int64_t)0))))) {
            bool _lin_ret = true;
            return _lin_ret;
        }
        _lin_b1 = ((v_c1 == ((uint8_t)46u)) && (((uint8_t)(((v_name)[((int64_t)2)]))) == ((uint8_t)(((int64_t)0)))));
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

static void lin_fn_PlatSortRtStrings(lin_T_RtString * v_arr, int64_t v_count) {
    if ((v_count <= ((int64_t)1))) {
        return;
    }
    {
        int64_t v_gap = ((v_count) / (((int64_t)2)));
        while ((v_gap > ((int64_t)0))) {
            int64_t v_i = v_gap;
            while ((v_i < v_count)) {
                lin_T_RtString v_tmp = (*(((v_arr) + (v_i))));
                int64_t v_j = v_i;
                while (((v_j >= v_gap) && (lin_fn_PlatCmpRtStr((*(((v_arr) + ((v_j - v_gap))))), v_tmp) > ((int)(((int64_t)0)))))) {
                    (*(((v_arr) + (v_j)))) = (*(((v_arr) + ((v_j - v_gap)))));
                    v_j -= v_gap;
                }
                (*(((v_arr) + (v_j)))) = v_tmp;
                v_i += ((int64_t)1);
            }
            v_gap /= ((int64_t)2);
        }
    }
}

static void lin_fn_PlatMkdirSingle(char * v_path) {
    {
        mkdir(v_path, ((uint32_t)(((int64_t)0x1ED))));
    }
}

static void * lin_fn_UnixThreadEntry(void * v_arg) {
    lin_rt_task_run_and_cleanup(v_arg);
    void * _lin_ret = ((void *)NULL);
    return _lin_ret;
}

static void lin_fn_SbGrow(lin_T_RtStringBuilder * v_sbPtr, int64_t v_extra) {
    {
        lin_T_RtStringBuilder v_sb = (*(v_sbPtr));
        if (((((v_sb).f_len + v_extra) + ((int64_t)1)) <= (v_sb).f_cap)) {
            return;
        }
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        int64_t v_ncap = ((v_sb).f_cap * ((int64_t)2));
        while ((v_ncap < (((v_sb).f_len + v_extra) + ((int64_t)1)))) {
            v_ncap *= ((int64_t)2);
        }
        char * v_nbuf = lin_fn_GcAllocRawBytes(v_ncap);
        if (((v_sb).f_len > ((int64_t)0))) {
            memcpy(((void *)(v_nbuf)), ((void *)((v_sb).f_data)), ((size_t)((v_sb).f_len)));
        }
        (v_sb).f_data = v_nbuf;
        (v_sb).f_cap = v_ncap;
        (*(v_sbPtr)) = v_sb;
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
    }
}

static void lin_fn_SbAppendCstrLen(lin_T_RtStringBuilder * v_sbPtr, char * v_p, int64_t v_len) {
    if ((v_len <= ((int64_t)0))) {
        return;
    }
    {
        lin_fn_SbGrow(v_sbPtr, v_len);
        lin_T_RtStringBuilder v_sb = (*(v_sbPtr));
        memcpy(((void *)((((v_sb).f_data) + ((v_sb).f_len)))), ((void *)(v_p)), ((size_t)(v_len)));
        (v_sb).f_len += v_len;
        (*(v_sbPtr)) = v_sb;
    }
}

static void lin_fn_NotifyChanWaiters(lin_T_RtChannel * v_chPtr) {
    {
        lin_T_RtChanWaitNode * v_w = (v_chPtr)->f_waiters;
        while ((!(((v_w) == NULL)))) {
            lin_T_RtSelectSignal * v_sig = (v_w)->f_sig;
            if ((!(((v_sig) == NULL)))) {
                lin_plat_mutex_lock((v_sig)->f_lock);
                (v_sig)->f_notified = true;
                lin_plat_cond_signal((v_sig)->f_cond);
                lin_plat_mutex_unlock((v_sig)->f_lock);
            }
            v_w = (v_w)->f_next;
        }
    }
}

static lin_T_RtSelectSignal * lin_fn_EnsureSelectSignal(void) {
    lin_T_RtSelectSignal * _lin_b1 = {0};
    {
        lin_T_RtSelectSignal * v_sig = (&(lin_g_gSelectSignal));
        if ((!((v_sig)->f_inited))) {
            (v_sig)->f_lock = lin_plat_mutex_create();
            (v_sig)->f_cond = lin_plat_cond_create();
            (v_sig)->f_notified = false;
            (v_sig)->f_inited = true;
        }
        _lin_b1 = v_sig;
    }
    lin_T_RtSelectSignal * _lin_ret = _lin_b1;
    return _lin_ret;
}

static int64_t lin_fn_SelectRunWithBufs(lin_T_RtSelectCase * v_casesPtr, int64_t v_count, bool v_hasDefault, bool * v_outOk, lin_T_RtChannel * * v_uniqChans, lin_T_RtChanWaitNode * v_waitNodes) {
    int64_t _lin_b1 = {0};
    {
        int64_t v_uniqCount = ((int64_t)0);
        int64_t v_ci = ((int64_t)0);
        while ((v_ci < v_count)) {
            lin_T_RtSelectCase v_c = ((v_casesPtr)[v_ci]);
            if ((((v_c).f_kind != ((int)(((int64_t)0)))) && (!((((v_c).f_ch) == NULL))))) {
                bool v_seen = false;
                int64_t v_ui = ((int64_t)0);
                while ((v_ui < v_uniqCount)) {
                    if ((((int64_t)(uintptr_t)(((v_uniqChans)[v_ui]))) == ((int64_t)(uintptr_t)((v_c).f_ch)))) {
                        v_seen = true;
                        break;
                    }
                    v_ui += ((int64_t)1);
                }
                if ((!(v_seen))) {
                    ((v_uniqChans)[v_uniqCount]) = (v_c).f_ch;
                    v_uniqCount += ((int64_t)1);
                }
            }
            v_ci += ((int64_t)1);
        }
        if ((v_uniqCount == ((int64_t)0))) {
            if ((!(((v_outOk) == NULL)))) {
                (*(v_outOk)) = false;
            }
            if (v_hasDefault) {
                int64_t _lin_ret = (-((int64_t)1));
                return _lin_ret;
            }
            lin_T_RtSelectSignal * v_sig = lin_fn_EnsureSelectSignal();
            lin_plat_mutex_lock((v_sig)->f_lock);
            (v_sig)->f_notified = false;
            while ((!((v_sig)->f_notified))) {
                lin_plat_cond_wait((v_sig)->f_cond, (v_sig)->f_lock);
            }
            lin_plat_mutex_unlock((v_sig)->f_lock);
            int64_t _lin_ret = (-((int64_t)1));
            return _lin_ret;
        }
        int64_t v_si = ((int64_t)1);
        while ((v_si < v_uniqCount)) {
            lin_T_RtChannel * v_key = ((v_uniqChans)[v_si]);
            int64_t v_sj = (v_si - ((int64_t)1));
            while (((v_sj >= ((int64_t)0)) && (((int64_t)(uintptr_t)(((v_uniqChans)[v_sj]))) > ((int64_t)(uintptr_t)(v_key))))) {
                ((v_uniqChans)[(v_sj + ((int64_t)1))]) = ((v_uniqChans)[v_sj]);
                v_sj -= ((int64_t)1);
            }
            ((v_uniqChans)[(v_sj + ((int64_t)1))]) = v_key;
            v_si += ((int64_t)1);
        }
        lin_g_gSelectRng = ((lin_g_gSelectRng * ((uint64_t)6364136223846793005ULL)) + ((uint64_t)1442695040888963407ULL));
        int64_t v_startOff = ((((int64_t)(((lin_g_gSelectRng >> ((int64_t)16)) & ((uint64_t)0x7FFFFFFFFFFFFFFFULL))))) % (v_count));
        lin_T_RtSelectSignal * v_sig = lin_fn_EnsureSelectSignal();
        while (true) {
            int64_t v_li = ((int64_t)0);
            while ((v_li < v_uniqCount)) {
                lin_plat_chan_lock((((v_uniqChans)[v_li]))->f_osSync);
                v_li += ((int64_t)1);
            }
            int64_t v_k = ((int64_t)0);
            while ((v_k < v_count)) {
                int64_t v_idx = (((v_startOff + v_k)) % (v_count));
                lin_T_RtSelectCase v_c = ((v_casesPtr)[v_idx]);
                if ((((v_c).f_kind == ((int)(((int64_t)1)))) && (!((((v_c).f_ch) == NULL))))) {
                    lin_T_RtChannel v_ch = (*((v_c).f_ch));
                    if (((v_ch).f_count > ((int64_t)0))) {
                        int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
                        if (((!((((v_c).f_valPtr) == NULL))) && (v_esz > ((int64_t)0)))) {
                            memcpy((v_c).f_valPtr, ((void *)((((v_ch).f_buf) + ((v_esz * (v_ch).f_head))))), (v_ch).f_elemSize);
                        }
                        (v_ch).f_head = ((((v_ch).f_head + ((int64_t)1))) % ((v_ch).f_cap));
                        (v_ch).f_count -= ((int64_t)1);
                        (*((v_c).f_ch)) = v_ch;
                        lin_plat_chan_signal_not_full((v_ch).f_osSync);
                        lin_fn_NotifyChanWaiters((v_c).f_ch);
                        lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
                        if ((!(((v_outOk) == NULL)))) {
                            (*(v_outOk)) = true;
                        }
                        int64_t _lin_ret = v_idx;
                        return _lin_ret;
                    } else {
                        if ((v_ch).f_closed) {
                            if (((!((((v_c).f_valPtr) == NULL))) && (((int64_t)((v_ch).f_elemSize)) > ((int64_t)0)))) {
                                memset((v_c).f_valPtr, ((int)(((int64_t)0))), (v_ch).f_elemSize);
                            }
                            lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
                            if ((!(((v_outOk) == NULL)))) {
                                (*(v_outOk)) = false;
                            }
                            int64_t _lin_ret = v_idx;
                            return _lin_ret;
                        }
                    }
                } else {
                    if ((((v_c).f_kind == ((int)(((int64_t)2)))) && (!((((v_c).f_ch) == NULL))))) {
                        lin_T_RtChannel v_ch = (*((v_c).f_ch));
                        if ((v_ch).f_closed) {
                            lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
                            if ((!(((v_outOk) == NULL)))) {
                                (*(v_outOk)) = false;
                            }
                            int64_t _lin_ret = v_idx;
                            return _lin_ret;
                        } else {
                            if (((v_ch).f_count < (v_ch).f_cap)) {
                                int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
                                int64_t v_tail = ((((v_ch).f_head + (v_ch).f_count)) % ((v_ch).f_cap));
                                if (((!((((v_c).f_valPtr) == NULL))) && (v_esz > ((int64_t)0)))) {
                                    memcpy(((void *)((((v_ch).f_buf) + ((v_esz * v_tail))))), (v_c).f_valPtr, (v_ch).f_elemSize);
                                }
                                (v_ch).f_count += ((int64_t)1);
                                (*((v_c).f_ch)) = v_ch;
                                lin_plat_chan_signal_not_empty((v_ch).f_osSync);
                                lin_fn_NotifyChanWaiters((v_c).f_ch);
                                lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
                                if ((!(((v_outOk) == NULL)))) {
                                    (*(v_outOk)) = true;
                                }
                                int64_t _lin_ret = v_idx;
                                return _lin_ret;
                            }
                        }
                    }
                }
                v_k += ((int64_t)1);
            }
            if (v_hasDefault) {
                lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
                if ((!(((v_outOk) == NULL)))) {
                    (*(v_outOk)) = false;
                }
                int64_t _lin_ret = (-((int64_t)1));
                return _lin_ret;
            }
            lin_plat_mutex_lock((v_sig)->f_lock);
            (v_sig)->f_notified = false;
            lin_plat_mutex_unlock((v_sig)->f_lock);
            int64_t v_wi = ((int64_t)0);
            while ((v_wi < v_uniqCount)) {
                ((v_waitNodes)[v_wi]) = ((lin_T_RtChanWaitNode){ .f_sig = v_sig, .f_next = (((v_uniqChans)[v_wi]))->f_waiters });
                (((v_uniqChans)[v_wi]))->f_waiters = (&(((v_waitNodes)[v_wi])));
                v_wi += ((int64_t)1);
            }
            lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
            lin_plat_mutex_lock((v_sig)->f_lock);
            while ((!((v_sig)->f_notified))) {
                lin_plat_cond_wait((v_sig)->f_cond, (v_sig)->f_lock);
            }
            lin_plat_mutex_unlock((v_sig)->f_lock);
            int64_t v_ri = ((int64_t)0);
            while ((v_ri < v_uniqCount)) {
                lin_plat_chan_lock((((v_uniqChans)[v_ri]))->f_osSync);
                lin_T_RtChanWaitNode * v_prev = ((lin_T_RtChanWaitNode *)NULL);
                lin_T_RtChanWaitNode * v_cur = (((v_uniqChans)[v_ri]))->f_waiters;
                lin_T_RtChanWaitNode * v_target = (&(((v_waitNodes)[v_ri])));
                while ((!(((v_cur) == NULL)))) {
                    if ((((int64_t)(uintptr_t)(v_cur)) == ((int64_t)(uintptr_t)(v_target)))) {
                        if (((v_prev) == NULL)) {
                            (((v_uniqChans)[v_ri]))->f_waiters = (v_cur)->f_next;
                        } else {
                            (v_prev)->f_next = (v_cur)->f_next;
                        }
                        break;
                    }
                    v_prev = v_cur;
                    v_cur = (v_cur)->f_next;
                }
                v_ri += ((int64_t)1);
            }
            lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
        }
        _lin_b1 = (-((int64_t)1));
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

static void lin_fn_DeferResetThread(void) {
    {
        lin_g_gDeferBuf = ((uint8_t *)NULL);
        lin_g_gDeferCap = ((size_t)(((int64_t)0)));
        lin_g_gDeferUsed = ((size_t)(((int64_t)0)));
        lin_g_gDeferTopOff = ((size_t)(((int64_t)0)));
    }
}

static void lin_fn_LinTaskRecoverTramp(void * v_rawTask) {
    {
        lin_T_RtTask v_t = (*(((lin_T_RtTask *)(v_rawTask))));
        ((v_t).f_fn)((v_t).f_env, (v_t).f_res);
    }
}

static void lin_fn_DeferMarkGcEntries(void) {
    {
        if (((lin_g_gDeferBuf) == NULL)) {
            return;
        }
        int64_t v_off = ((int64_t)(lin_g_gDeferTopOff));
        while ((v_off != ((int64_t)0))) {
            lin_T_RtDeferEntry v_de = (*(((lin_T_RtDeferEntry *)(((lin_g_gDeferBuf) + (v_off))))));
            if (((!((((v_de).f_trace) == NULL))) && (((int64_t)((v_de).f_envSize)) > ((int64_t)0)))) {
                ((v_de).f_trace)(((void *)(((((lin_g_gDeferBuf) + (v_off))) + (((int64_t)sizeof(lin_T_RtDeferEntry)))))));
            }
            v_off = ((int64_t)((v_de).f_prevTopOff));
        }
    }
}

static int lin_fn_PlatCmpRtStr(lin_T_RtString v_a, lin_T_RtString v_b) {
    int _lin_b1 = {0};
    {
        int64_t _lin_b2 = {0};
        if (((v_a).f_len < (v_b).f_len)) {
            _lin_b2 = (v_a).f_len;
        } else {
            _lin_b2 = (v_b).f_len;
        }
        int64_t v_minLen = _lin_b2;
        if ((((v_minLen > ((int64_t)0)) && (!((((v_a).f_data) == NULL)))) && (!((((v_b).f_data) == NULL))))) {
            int v_cmp = memcmp(((void *)((v_a).f_data)), ((void *)((v_b).f_data)), ((size_t)(v_minLen)));
            if ((v_cmp != ((int)(((int64_t)0))))) {
                int _lin_ret = v_cmp;
                return _lin_ret;
            }
        }
        if (((v_a).f_len < (v_b).f_len)) {
            int _lin_ret = ((int)((-(((int64_t)1)))));
            return _lin_ret;
        }
        if (((v_a).f_len > (v_b).f_len)) {
            int _lin_ret = ((int)(((int64_t)1)));
            return _lin_ret;
        }
        _lin_b1 = ((int)(((int64_t)0)));
    }
    int _lin_ret = _lin_b1;
    return _lin_ret;
}

static void lin_fn_SelectUnlockAll(lin_T_RtChannel * * v_uniqChans, int64_t v_uniqCount) {
    {
        int64_t v_i = (v_uniqCount - ((int64_t)1));
        while ((v_i >= ((int64_t)0))) {
            lin_plat_chan_unlock((((v_uniqChans)[v_i]))->f_osSync);
            v_i -= ((int64_t)1);
        }
    }
}

#endif
#else
#if defined(__aarch64__) || defined(__arm64__)
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

typedef struct lin_T_RtUnixChanSync lin_T_RtUnixChanSync;
typedef struct lin_T_RtTypeDesc lin_T_RtTypeDesc;
typedef struct lin_T_RtGcRootFrame lin_T_RtGcRootFrame;
typedef struct lin_T_RtGcHeader lin_T_RtGcHeader;
typedef struct lin_T_RtDeferEntry lin_T_RtDeferEntry;
typedef struct lin_T_RtString lin_T_RtString;
typedef struct lin_T_RtStringBuilder lin_T_RtStringBuilder;
typedef struct lin_T_RtList lin_T_RtList;
typedef struct lin_T_RtSlice lin_T_RtSlice;
typedef struct lin_T_RtMap lin_T_RtMap;
typedef struct lin_T_RtMutex lin_T_RtMutex;
typedef struct lin_T_RtSelectSignal lin_T_RtSelectSignal;
typedef struct lin_T_RtChanWaitNode lin_T_RtChanWaitNode;
typedef struct lin_T_RtSelectCase lin_T_RtSelectCase;
typedef struct lin_T_RtChannel lin_T_RtChannel;
typedef struct lin_T_RtTask lin_T_RtTask;
typedef struct lin_E_AttrTarget lin_E_AttrTarget;
typedef struct lin_E_TargetOS lin_E_TargetOS;
typedef struct lin_E_TargetArch lin_E_TargetArch;
typedef struct lin_E_BuildMode lin_E_BuildMode;
typedef struct lin_E_Ordering lin_E_Ordering;
typedef struct lin_E_ChanSendError lin_E_ChanSendError;
typedef struct lin_E_TrySend lin_E_TrySend;
typedef void (*lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)(void *);
typedef uint64_t (*lin_CF_CFunc_Fn_RawPtr__CVoid__U64)(void *);
typedef bool (*lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool)(void *, void *);
typedef void (*lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Unit)(void *, void *);
typedef void (*lin_CF_CFunc_Fn__Unit)(void);
typedef void * (*lin_CF_CFunc_Fn_RawPtr__CVoid__RawPtr__CVoid)(void *);

typedef struct { uint64_t data[8]; } lin_Arr_U64_8;
typedef struct { uint8_t data[4096]; } lin_Arr_U8_4096;
typedef struct { uint64_t data[4]; } lin_Arr_U64_4;
typedef struct { char data[128]; } lin_Arr_CChar_128;
typedef struct { char data[512]; } lin_Arr_CChar_512;
typedef struct { int64_t data[2]; } lin_Arr_I64_2;
typedef struct { char data[32]; } lin_Arr_CChar_32;
typedef struct { char data[64]; } lin_Arr_CChar_64;
typedef struct { char data[4]; } lin_Arr_CChar_4;
typedef struct { lin_T_RtChannel * data[64]; } lin_Arr_RawPtr__RtChannel_64;
struct lin_T_RtUnixChanSync {
    lin_Arr_U64_8 f_mu;
    lin_Arr_U64_8 f_notEmpty;
    lin_Arr_U64_8 f_notFull;
};
struct lin_T_RtTypeDesc {
    char * f_name;
    size_t f_size;
    size_t f_ptrCount;
    size_t * f_ptrOffsets;
    lin_CF_CFunc_Fn_RawPtr__CVoid__Unit f_trace;
};
struct lin_T_RtGcRootFrame {
    lin_T_RtGcRootFrame * f_prev;
    size_t f_count;
    void * * * f_slots;
    void * f_tracedAddr;
    lin_CF_CFunc_Fn_RawPtr__CVoid__Unit f_tracedFn;
};
struct lin_T_RtGcHeader {
    lin_T_RtGcHeader * f_next;
    lin_T_RtTypeDesc * f_desc;
    uint8_t f_marked;
};
struct lin_T_RtDeferEntry {
    lin_CF_CFunc_Fn_RawPtr__CVoid__Unit f_fn;
    lin_CF_CFunc_Fn_RawPtr__CVoid__Unit f_trace;
    size_t f_prevTopOff;
    size_t f_prevUsed;
    size_t f_envSize;
    size_t f_pad;
};
struct lin_T_RtString {
    char * f_data;
    int64_t f_len;
    uint8_t f_heap;
};
struct lin_T_RtStringBuilder {
    char * f_data;
    int64_t f_len;
    int64_t f_cap;
};
struct lin_T_RtList {
    void * f_data;
    int64_t f_len;
    int64_t f_cap;
    size_t f_elemSize;
    int f_elemKind;
    lin_T_RtTypeDesc * f_elemDesc;
};
struct lin_T_RtSlice {
    void * f_data;
    int64_t f_len;
};
struct lin_T_RtMap {
    uint8_t * f_states;
    uint8_t * f_keys;
    uint8_t * f_vals;
    int64_t f_len;
    int64_t f_cap;
    size_t f_keySize;
    size_t f_valSize;
    lin_CF_CFunc_Fn_RawPtr__CVoid__U64 f_hash;
    lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool f_eq;
    int f_keyKind;
    lin_T_RtTypeDesc * f_keyDesc;
    int f_valKind;
    lin_T_RtTypeDesc * f_valDesc;
};
struct lin_T_RtMutex {
    void * f_val;
    size_t f_valSize;
    int f_valKind;
    lin_T_RtTypeDesc * f_valDesc;
    void * f_osLock;
};
struct lin_T_RtSelectSignal {
    void * f_lock;
    void * f_cond;
    bool f_notified;
    bool f_inited;
};
struct lin_T_RtChanWaitNode {
    lin_T_RtSelectSignal * f_sig;
    lin_T_RtChanWaitNode * f_next;
};
struct lin_T_RtSelectCase {
    lin_T_RtChannel * f_ch;
    int f_kind;
    void * f_valPtr;
};
struct lin_T_RtChannel {
    uint8_t * f_buf;
    int64_t f_cap;
    int64_t f_head;
    int64_t f_count;
    size_t f_elemSize;
    int f_elemKind;
    lin_T_RtTypeDesc * f_elemDesc;
    bool f_closed;
    void * f_osSync;
    lin_T_RtChanWaitNode * f_waiters;
};
struct lin_T_RtTask {
    lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Unit f_fn;
    void * f_env;
    void * f_res;
    size_t f_resSize;
    int f_resKind;
    lin_T_RtTypeDesc * f_resDesc;
    bool f_panicked;
    lin_T_RtString f_panicMsg;
    bool f_joined;
    void * f_osThread;
};
struct lin_E_AttrTarget {
    int32_t tag;
};
struct lin_E_TargetOS {
    int32_t tag;
};
struct lin_E_TargetArch {
    int32_t tag;
};
struct lin_E_BuildMode {
    int32_t tag;
};
struct lin_E_Ordering {
    int32_t tag;
};
struct lin_E_ChanSendError {
    int32_t tag;
};
struct lin_E_TrySend {
    int32_t tag;
};

typedef struct { lin_T_RtChanWaitNode data[64]; } lin_Arr_RtChanWaitNode_64;
lin_T_RtList * lin_list_new_traced(size_t v_elemSizeIn, int64_t v_initCapIn, int v_kind, lin_T_RtTypeDesc * v_elemDesc);
lin_T_RtList * lin_list_new(size_t v_elemSize, int64_t v_initCap);
void lin_list_ensure(lin_T_RtList * v_lPtr, int64_t v_need);
void lin_list_check_bounds(int64_t v_idx, int64_t v_len);
lin_T_RtSlice lin_list_slice(lin_T_RtList * v_lPtr, int64_t v_startIn, int64_t v_endIn);
lin_T_RtSlice lin_slice_sub(lin_T_RtSlice v_s, int64_t v_startIn, int64_t v_endIn, size_t v_elemSize);
uint64_t lin_hash_i64(void * v_key);
bool lin_eq_i64_ptr(void * v_a, void * v_b);
uint64_t lin_hash_str(void * v_key);
bool lin_eq_str_ptr(void * v_a, void * v_b);
static void lin_fn_MapAllocBuckets(lin_T_RtMap * v_mPtr, int64_t v_cap);
lin_T_RtMap * lin_map_new_traced2(size_t v_keySizeIn, size_t v_valSize, lin_CF_CFunc_Fn_RawPtr__CVoid__U64 v_hashFn, lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool v_eqFn, int v_keyKind, lin_T_RtTypeDesc * v_keyDesc, int v_valKind, lin_T_RtTypeDesc * v_valDesc);
lin_T_RtMap * lin_map_new_traced(size_t v_keySizeIn, size_t v_valSize, lin_CF_CFunc_Fn_RawPtr__CVoid__U64 v_hashFn, lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool v_eqFn, int v_keyKind, int v_valKind, lin_T_RtTypeDesc * v_valDesc);
lin_T_RtMap * lin_map_new(size_t v_keySize, size_t v_valSize, lin_CF_CFunc_Fn_RawPtr__CVoid__U64 v_hashFn, lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool v_eqFn);
static void lin_fn_MapRehash(lin_T_RtMap * v_mPtr, int64_t v_newCap);
void lin_map_set(lin_T_RtMap * v_mPtr, void * v_key, void * v_val);
static int64_t lin_fn_MapFind(lin_T_RtMap * v_mPtr, void * v_key);
bool lin_map_get(lin_T_RtMap * v_mPtr, void * v_key, void * v_outVal);
bool lin_map_has(lin_T_RtMap * v_mPtr, void * v_key);
bool lin_map_delete(lin_T_RtMap * v_mPtr, void * v_key);
int64_t lin_map_len(lin_T_RtMap * v_mPtr);
int64_t lin_map_cap(lin_T_RtMap * v_mPtr);
bool lin_map_entry_at(lin_T_RtMap * v_mPtr, int64_t v_idx, void * v_outKey, void * v_outVal);
size_t lin_defer_mark(void);
void lin_defer_push(lin_CF_CFunc_Fn_RawPtr__CVoid__Unit v_fn, lin_CF_CFunc_Fn_RawPtr__CVoid__Unit v_trace, void * v_env, size_t v_envSize);
void lin_defer_run_until(size_t v_mark);
static void lin_fn_DeferMarkGcEntries(void);
size_t lin_rt_defer_used(void);
void lin_rt_defer_restore(size_t v_topOff, size_t v_used);
static void lin_fn_DeferResetThread(void);
static void lin_fn_DeferCleanupThread(void);
static void lin_fn_TraceStringBuilder(void * v_raw);
static void lin_fn_TraceList(void * v_raw);
static void lin_fn_TraceMap(void * v_raw);
static void lin_fn_TraceChannel(void * v_raw);
static void lin_fn_TraceMutex(void * v_raw);
static void lin_fn_TraceTask(void * v_raw);
static void lin_fn_GcMarkElem(uint8_t * v_elem, int v_kind, lin_T_RtTypeDesc * v_desc);
static void lin_fn_GcMarkPtr(void * v_payload);
void lin_gc_mark(void * v_payload);
void lin_gc_mark_str(lin_T_RtString v_s);
void lin_gc_trace_str(void * v_raw);
static void lin_fn_GcCollectLocked(void);
void lin_gc_collect(void);
static void * lin_fn_GcAllocRaw(lin_T_RtTypeDesc * v_desc, size_t v_payloadSize);
void * lin_gc_alloc(lin_T_RtTypeDesc * v_desc);
void lin_gc_shutdown(void);
size_t lin_gc_live_objects(void);
int lin_rt_gc_inhibit_get(void);
void lin_rt_gc_inhibit_set(int v_v);
void * lin_rt_gc_alloc_bytes(size_t v_sz);
_Noreturn void lin_os_exit(int64_t v_code);
_Noreturn void lin_panic(lin_T_RtString v_msg);
static void lin_fn_TestFailCstr(char * v_msg);
void lin_assert(bool v_cond, lin_T_RtString v_msg);
void lin_assert_eq_i64(int64_t v_actual, int64_t v_expected);
void lin_assert_eq_f64(double v_actual, double v_expected);
void lin_assert_eq_bool(bool v_actual, bool v_expected);
void lin_assert_eq_str(lin_T_RtString v_actual, lin_T_RtString v_expected);
void lin_assert_ne_i64(int64_t v_actual, int64_t v_expected);
void lin_assert_ne_f64(double v_actual, double v_expected);
void lin_assert_ne_bool(bool v_actual, bool v_expected);
void lin_assert_ne_str(lin_T_RtString v_actual, lin_T_RtString v_expected);
lin_T_RtString lin_test_temp_dir(lin_T_RtString v_testName);
void lin_bench_keep(void * v_p);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int64_t write(int, void *, size_t);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int64_t read(int, void *, size_t);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int clock_gettime(int, int64_t *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int mkdir(char *, uint32_t);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern void * opendir(char *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern void * readdir(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int closedir(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_mutex_init(void *, void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_mutex_lock(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_mutex_unlock(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_cond_init(void *, void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_cond_wait(void *, void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_cond_signal(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_cond_broadcast(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_once(void *, lin_CF_CFunc_Fn__Unit);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_create(void * *, void *, lin_CF_CFunc_Fn_RawPtr__CVoid__RawPtr__CVoid, void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_join(void *, void * *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
static void lin_fn_UnixInitGcMutex(void);
void lin_plat_gc_lock(void);
void lin_plat_gc_unlock(void);
static void lin_fn_UnixWriteFdRaw(int v_fd, char * v_data, int64_t v_len, bool v_nl);
void lin_plat_write_stdout(char * v_data, int64_t v_len, bool v_nl);
void lin_plat_write_stderr(char * v_data, int64_t v_len, bool v_nl);
void lin_plat_write_panic(char * v_data, int64_t v_len);
void lin_plat_flush_stdout(void);
void lin_os_write_stdout(lin_T_RtString v_s);
static bool lin_fn_PlatReadStdinByte(uint8_t * v_outByte);
lin_T_RtString lin_os_read_stdin_line(void);
static int64_t lin_fn_PlatReadStdinExact(uint8_t * v_buf, int64_t v_n);
lin_T_RtString lin_os_read_stdin_bytes(int64_t v_n);
static void lin_fn_PlatInitConsoleUtf8(void);
void lin_set_args(int v_argc, char * * v_argv);
static void lin_fn_ListPushRtString(lin_T_RtList * v_lPtr, lin_T_RtString v_s);
lin_T_RtList * lin_os_args(void);
lin_T_RtString lin_os_env(lin_T_RtString v_name);
lin_T_RtString lin_os_read_file(lin_T_RtString v_path);
bool lin_os_write_file(lin_T_RtString v_path, lin_T_RtString v_content);
void * lin_fs_open(lin_T_RtString v_path, lin_T_RtString v_mode);
int64_t lin_fs_write(void * v_fp, lin_T_RtString v_content);
lin_T_RtString lin_fs_read_chunk(void * v_fp, int64_t v_cap);
void lin_fs_close(void * v_fp);
bool lin_os_is_dir(lin_T_RtString v_path);
static bool lin_fn_IsDotOrDotDot(char * v_name);
static int lin_fn_PlatCmpRtStr(lin_T_RtString v_a, lin_T_RtString v_b);
static void lin_fn_PlatSortRtStrings(lin_T_RtString * v_arr, int64_t v_count);
static int64_t lin_fn_UnixDirentNameOff(void);
lin_T_RtList * lin_os_list_dir(lin_T_RtString v_dir);
static void lin_fn_PlatMkdirSingle(char * v_path);
bool lin_os_mkdir_all(lin_T_RtString v_dir);
bool lin_os_remove(lin_T_RtString v_path);
int64_t lin_os_now_nanos(void);
int64_t lin_os_run_cmd(lin_T_RtString v_cmd);
lin_T_RtString lin_os_host_os(void);
lin_T_RtString lin_os_host_arch(void);
void lin_bench_run(char * v_name, lin_CF_CFunc_Fn__Unit v_fn);
void lin_bench_iter(lin_T_RtString v_name, int64_t v_bytesPerOp, lin_CF_CFunc_Fn_RawPtr__CVoid__Unit v_fn, void * v_env);
void * lin_plat_mutex_create(void);
void lin_plat_mutex_lock(void * v_m);
void lin_plat_mutex_unlock(void * v_m);
void * lin_plat_chan_create(void);
void lin_plat_chan_lock(void * v_s);
void lin_plat_chan_unlock(void * v_s);
void lin_plat_chan_wait_not_empty(void * v_s);
void lin_plat_chan_wait_not_full(void * v_s);
void lin_plat_chan_signal_not_empty(void * v_s);
void lin_plat_chan_signal_not_full(void * v_s);
void lin_plat_chan_broadcast_all(void * v_s);
void * lin_plat_cond_create(void);
void lin_plat_cond_wait(void * v_c, void * v_lock);
void lin_plat_cond_signal(void * v_c);
static void * lin_fn_UnixThreadEntry(void * v_arg);
void * lin_plat_thread_spawn(void * v_taskPtr);
void lin_plat_thread_join(void * v_handle);
static char * lin_fn_GcAllocRawBytes(int64_t v_sz);
lin_T_RtString lin_str_concat(lin_T_RtString v_a, lin_T_RtString v_b);
uint8_t lin_str_byte_at(lin_T_RtString v_s, int64_t v_idx);
lin_T_RtString lin_str_slice(lin_T_RtString v_s, int64_t v_startIn, int64_t v_endIn);
bool lin_str_contains(lin_T_RtString v_s, lin_T_RtString v_sub);
lin_T_RtString lin_i64_to_str(int64_t v_n);
void * lin_raw_alloc(int64_t v_bytes);
void lin_raw_free(void * v_ptr);
uint8_t * lin_str_as_raw_ptr(lin_T_RtString v_s);
uint8_t * lin_str_to_cstr(lin_T_RtString v_s);
lin_T_RtString lin_str_from_cstr(uint8_t * v_p);
lin_T_RtString lin_str_from_bytes(uint8_t * v_p, int64_t v_len);
lin_T_RtStringBuilder * lin_sb_new(void);
static void lin_fn_SbGrow(lin_T_RtStringBuilder * v_sbPtr, int64_t v_extra);
void lin_sb_append(lin_T_RtStringBuilder * v_sbPtr, lin_T_RtString v_s);
static void lin_fn_SbAppendCstrLen(lin_T_RtStringBuilder * v_sbPtr, char * v_p, int64_t v_len);
void lin_sb_append_i64(lin_T_RtStringBuilder * v_sbPtr, int64_t v_n);
void lin_sb_append_u64(lin_T_RtStringBuilder * v_sbPtr, uint64_t v_n);
void lin_sb_append_f64(lin_T_RtStringBuilder * v_sbPtr, double v_v);
void lin_sb_append_bool(lin_T_RtStringBuilder * v_sbPtr, bool v_b);
void lin_sb_append_char(lin_T_RtStringBuilder * v_sbPtr, uint32_t v_c);
void lin_sb_append_rune(lin_T_RtStringBuilder * v_sbPtr, uint32_t v_cp);
int64_t lin_sb_len(lin_T_RtStringBuilder * v_sbPtr);
lin_T_RtString lin_sb_build(lin_T_RtStringBuilder * v_sbPtr);
void lin_print_i64(int64_t v_v, bool v_nl);
void lin_print_u64(uint64_t v_v, bool v_nl);
void lin_print_f64(double v_v, bool v_nl);
void lin_print_bool(bool v_v, bool v_nl);
void lin_print_char(uint32_t v_v, bool v_nl);
void lin_print_str(lin_T_RtString v_s, bool v_nl);
lin_T_RtMutex * lin_mutex_new_traced(size_t v_valSizeIn, void * v_initVal, int v_valKind, lin_T_RtTypeDesc * v_valDesc);
lin_T_RtMutex * lin_mutex_new(void);
void * lin_mutex_val_ptr(lin_T_RtMutex * v_mPtr);
void lin_mutex_lock(lin_T_RtMutex * v_mPtr);
void lin_mutex_unlock(lin_T_RtMutex * v_mPtr);
lin_T_RtChannel * lin_chan_new_traced(size_t v_elemSizeIn, int64_t v_capIn, int v_elemKind, lin_T_RtTypeDesc * v_elemDesc);
static void lin_fn_NotifyChanWaiters(lin_T_RtChannel * v_chPtr);
bool lin_chan_send_res(lin_T_RtChannel * v_chPtr, void * v_val);
int lin_chan_try_send(lin_T_RtChannel * v_chPtr, void * v_val);
bool lin_chan_recv(lin_T_RtChannel * v_chPtr, void * v_outVal);
int lin_chan_try_recv(lin_T_RtChannel * v_chPtr, void * v_outVal);
void lin_chan_close(lin_T_RtChannel * v_chPtr);
int64_t lin_chan_len(lin_T_RtChannel * v_chPtr);
int64_t lin_chan_cap(lin_T_RtChannel * v_chPtr);
bool lin_chan_is_closed(lin_T_RtChannel * v_chPtr);
static lin_T_RtSelectSignal * lin_fn_EnsureSelectSignal(void);
static void lin_fn_SelectUnlockAll(lin_T_RtChannel * * v_uniqChans, int64_t v_uniqCount);
static int64_t lin_fn_SelectRunWithBufs(lin_T_RtSelectCase * v_casesPtr, int64_t v_count, bool v_hasDefault, bool * v_outOk, lin_T_RtChannel * * v_uniqChans, lin_T_RtChanWaitNode * v_waitNodes);
int64_t lin_chan_select(lin_T_RtSelectCase * v_casesPtr, int64_t v_count, bool v_hasDefault, bool * v_outOk);
static void lin_fn_LinTaskRecoverTramp(void * v_rawTask);
void lin_rt_task_run_and_cleanup(void * v_rawTask);
lin_T_RtTask * lin_task_spawn_traced(lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Unit v_fn, void * v_env, size_t v_resSizeIn, int v_resKind, lin_T_RtTypeDesc * v_resDesc);
void lin_task_join_val(lin_T_RtTask * v_tPtr, void * v_outRes);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern void * lin_plat_try_recover_unwind(char *, int64_t, lin_T_RtGcRootFrame * *, size_t *, size_t *, int *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern _Noreturn void lin_plat_recover_longjmp(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern bool lin_recover_run(lin_CF_CFunc_Fn_RawPtr__CVoid__Unit, void *, lin_T_RtString *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern bool lin_plat_test_active(void);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern _Noreturn void lin_test_fail(lin_T_RtString);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
static lin_T_RtString lin_fn_RtStrLit(char * v_p, int64_t v_len);
static lin_T_RtString lin_fn_RtStrHeap(char * v_p, int64_t v_len);
static bool lin_fn_RtStrEq(lin_T_RtString v_a, lin_T_RtString v_b);
static const int lin_c_ELEM_RAW = ((int)0);
static const int lin_c_ELEM_PTR = ((int)1);
static const int lin_c_ELEM_STR = ((int)2);
static const int lin_c_ELEM_STRUCT = ((int)3);
static _Thread_local lin_Arr_U8_4096 lin_g_gDeferInline = ((lin_Arr_U8_4096){0});
static _Thread_local uint8_t * lin_g_gDeferBuf = ((uint8_t *)NULL);
static _Thread_local size_t lin_g_gDeferCap = ((uint64_t)0ULL);
static _Thread_local size_t lin_g_gDeferUsed = ((uint64_t)0ULL);
static _Thread_local size_t lin_g_gDeferTopOff = ((uint64_t)0ULL);
_Thread_local lin_T_RtGcRootFrame * lin_gc_top_frame = ((lin_T_RtGcRootFrame *)NULL);
static _Thread_local int lin_g_gGcInhibit = ((int)0);
static lin_T_RtGcHeader * lin_g_gGcHead = ((lin_T_RtGcHeader *)NULL);
static size_t lin_g_gGcLiveBytes = ((uint64_t)0ULL);
static size_t lin_g_gGcLiveCount = ((uint64_t)0ULL);
static size_t lin_g_gGcThreshold = (((int64_t)512) * ((int64_t)1024));
static int lin_g_gActiveThreads = ((int)0);
static lin_T_RtTypeDesc lin_g_gRawBytesDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"Bytes"), .f_size = ((size_t)(((int64_t)0))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)NULL) });
static lin_T_RtTypeDesc lin_g_gSbDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"StringBuilder"), .f_size = ((size_t)(((int64_t)sizeof(lin_T_RtStringBuilder)))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_TraceStringBuilder) });
static lin_T_RtTypeDesc lin_g_gListDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"List"), .f_size = ((size_t)(((int64_t)sizeof(lin_T_RtList)))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_TraceList) });
static lin_T_RtTypeDesc lin_g_gMapDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"Map"), .f_size = ((size_t)(((int64_t)sizeof(lin_T_RtMap)))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_TraceMap) });
static lin_T_RtTypeDesc lin_g_gChanDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"Channel"), .f_size = ((size_t)(((int64_t)sizeof(lin_T_RtChannel)))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_TraceChannel) });
static lin_T_RtTypeDesc lin_g_gMutexDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"Mutex"), .f_size = ((size_t)(((int64_t)sizeof(lin_T_RtMutex)))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_TraceMutex) });
static lin_T_RtTypeDesc lin_g_gTaskDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"Task"), .f_size = ((size_t)(((int64_t)sizeof(lin_T_RtTask)))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_TraceTask) });
static int64_t lin_g_gTestTmpSeq = ((int64_t)0);
static void * lin_g_gBenchSink = ((void *)NULL);
static int lin_g_gArgc = ((int)(((int64_t)0)));
static char * * lin_g_gArgv = ((char * *)NULL);
static lin_Arr_U64_4 lin_g_gUnixGcOnce = ((lin_Arr_U64_4){0});
static lin_Arr_U64_8 lin_g_gUnixGcMutex = ((lin_Arr_U64_8){0});
static _Thread_local lin_T_RtSelectSignal lin_g_gSelectSignal = ((lin_T_RtSelectSignal){ .f_lock = ((void *)NULL), .f_cond = ((void *)NULL), .f_notified = false, .f_inited = false });
static _Thread_local uint64_t lin_g_gSelectRng = ((uint64_t)0x9E3779B97F4A7C15ULL);


static void lin_fn_TraceStringBuilder(void * v_raw) {
    {
        lin_T_RtStringBuilder v_sb = (*(((lin_T_RtStringBuilder *)(v_raw))));
        lin_fn_GcMarkPtr(((void *)((v_sb).f_data)));
    }
}

static void lin_fn_TraceList(void * v_raw) {
    {
        lin_T_RtList v_l = (*(((lin_T_RtList *)(v_raw))));
        lin_fn_GcMarkPtr((v_l).f_data);
        if (((!((((v_l).f_data) == NULL))) && ((v_l).f_elemKind != lin_c_ELEM_RAW))) {
            uint8_t * v_arr = ((uint8_t *)((v_l).f_data));
            int64_t v_esz = ((int64_t)((v_l).f_elemSize));
            int64_t v_i = ((int64_t)0);
            while ((v_i < (v_l).f_len)) {
                lin_fn_GcMarkElem(((v_arr) + ((v_esz * v_i))), (v_l).f_elemKind, (v_l).f_elemDesc);
                v_i += ((int64_t)1);
            }
        }
    }
}

static void lin_fn_TraceMap(void * v_raw) {
    {
        lin_T_RtMap v_m = (*(((lin_T_RtMap *)(v_raw))));
        lin_fn_GcMarkPtr(((void *)((v_m).f_states)));
        lin_fn_GcMarkPtr(((void *)((v_m).f_keys)));
        lin_fn_GcMarkPtr(((void *)((v_m).f_vals)));
        if (((!((((v_m).f_states) == NULL))) && (((v_m).f_keyKind != lin_c_ELEM_RAW) || ((v_m).f_valKind != lin_c_ELEM_RAW)))) {
            int64_t v_ksz = ((int64_t)((v_m).f_keySize));
            int64_t v_vsz = ((int64_t)((v_m).f_valSize));
            int64_t v_i = ((int64_t)0);
            while ((v_i < (v_m).f_cap)) {
                if (((((v_m).f_states)[v_i]) == ((uint8_t)(((int64_t)1))))) {
                    if (((!((((v_m).f_keys) == NULL))) && ((v_m).f_keyKind != lin_c_ELEM_RAW))) {
                        lin_fn_GcMarkElem((((v_m).f_keys) + ((v_ksz * v_i))), (v_m).f_keyKind, (v_m).f_keyDesc);
                    }
                    if (((!((((v_m).f_vals) == NULL))) && ((v_m).f_valKind != lin_c_ELEM_RAW))) {
                        lin_fn_GcMarkElem((((v_m).f_vals) + ((v_vsz * v_i))), (v_m).f_valKind, (v_m).f_valDesc);
                    }
                }
                v_i += ((int64_t)1);
            }
        }
    }
}

static void lin_fn_TraceChannel(void * v_raw) {
    {
        lin_T_RtChannel v_ch = (*(((lin_T_RtChannel *)(v_raw))));
        lin_fn_GcMarkPtr(((void *)((v_ch).f_buf)));
        if (((!((((v_ch).f_buf) == NULL))) && ((v_ch).f_elemKind != lin_c_ELEM_RAW))) {
            int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
            int64_t v_i = ((int64_t)0);
            while ((v_i < (v_ch).f_count)) {
                int64_t v_idx = ((((v_ch).f_head + v_i)) % ((v_ch).f_cap));
                lin_fn_GcMarkElem((((v_ch).f_buf) + ((v_esz * v_idx))), (v_ch).f_elemKind, (v_ch).f_elemDesc);
                v_i += ((int64_t)1);
            }
        }
    }
}

static void lin_fn_TraceMutex(void * v_raw) {
    {
        lin_T_RtMutex v_m = (*(((lin_T_RtMutex *)(v_raw))));
        lin_fn_GcMarkPtr((v_m).f_val);
        if (((!((((v_m).f_val) == NULL))) && ((v_m).f_valKind != lin_c_ELEM_RAW))) {
            lin_fn_GcMarkElem(((uint8_t *)((v_m).f_val)), (v_m).f_valKind, (v_m).f_valDesc);
        }
    }
}

static void lin_fn_TraceTask(void * v_raw) {
    {
        lin_T_RtTask v_t = (*(((lin_T_RtTask *)(v_raw))));
        lin_fn_GcMarkPtr((v_t).f_env);
        lin_fn_GcMarkPtr((v_t).f_res);
        if (((!((((v_t).f_res) == NULL))) && ((v_t).f_resKind != lin_c_ELEM_RAW))) {
            lin_fn_GcMarkElem(((uint8_t *)((v_t).f_res)), (v_t).f_resKind, (v_t).f_resDesc);
        }
        if ((v_t).f_panicked) {
            lin_gc_mark_str((v_t).f_panicMsg);
        }
    }
}

lin_T_RtList * lin_list_new_traced(size_t v_elemSizeIn, int64_t v_initCapIn, int v_kind, lin_T_RtTypeDesc * v_elemDesc) {
    lin_T_RtList * _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtList * v_lPtr = ((lin_T_RtList *)(lin_fn_GcAllocRaw((&(lin_g_gListDesc)), ((size_t)(((int64_t)sizeof(lin_T_RtList)))))));
        size_t _lin_b2 = {0};
        if ((((int64_t)(v_elemSizeIn)) > ((int64_t)0))) {
            _lin_b2 = v_elemSizeIn;
        } else {
            _lin_b2 = ((size_t)(((int64_t)1)));
        }
        size_t v_esz = _lin_b2;
        int64_t _lin_b3 = {0};
        if ((v_initCapIn > ((int64_t)0))) {
            _lin_b3 = v_initCapIn;
        } else {
            _lin_b3 = ((int64_t)4);
        }
        int64_t v_cap = _lin_b3;
        void * v_data = lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)((((int64_t)(v_esz)) * v_cap))));
        (*(v_lPtr)) = ((lin_T_RtList){ .f_data = v_data, .f_len = ((int64_t)0), .f_cap = v_cap, .f_elemSize = v_esz, .f_elemKind = v_kind, .f_elemDesc = v_elemDesc });
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = v_lPtr;
    }
    lin_T_RtList * _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtList * lin_list_new(size_t v_elemSize, int64_t v_initCap) {
    lin_T_RtList * _lin_ret = lin_list_new_traced(v_elemSize, v_initCap, lin_c_ELEM_RAW, ((lin_T_RtTypeDesc *)NULL));
    return _lin_ret;
}

void lin_list_ensure(lin_T_RtList * v_lPtr, int64_t v_need) {
    {
        lin_T_RtList v_l = (*(v_lPtr));
        if ((v_need <= (v_l).f_cap)) {
            return;
        }
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        int64_t _lin_b1 = {0};
        if (((v_l).f_cap > ((int64_t)0))) {
            _lin_b1 = ((v_l).f_cap * ((int64_t)2));
        } else {
            _lin_b1 = ((int64_t)4);
        }
        int64_t v_ncap = _lin_b1;
        while ((v_ncap < v_need)) {
            v_ncap *= ((int64_t)2);
        }
        int64_t v_esz = ((int64_t)((v_l).f_elemSize));
        void * v_ndata = lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)((v_esz * v_ncap))));
        if ((((v_l).f_len > ((int64_t)0)) && (!((((v_l).f_data) == NULL))))) {
            memcpy(v_ndata, (v_l).f_data, ((size_t)((v_esz * (v_l).f_len))));
        }
        (v_l).f_data = v_ndata;
        (v_l).f_cap = v_ncap;
        (*(v_lPtr)) = v_l;
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
    }
}

void lin_list_check_bounds(int64_t v_idx, int64_t v_len) {
    if (((v_idx < ((int64_t)0)) || (v_idx >= v_len))) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            int64_t v_n = ((int64_t)(snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"index %lld out of bounds (len %lld)"), ((long long)(v_idx)), ((long long)(v_len)))));
            lin_panic(lin_fn_RtStrLit(v_p, v_n));
        }
    }
}

lin_T_RtSlice lin_list_slice(lin_T_RtList * v_lPtr, int64_t v_startIn, int64_t v_endIn) {
    lin_T_RtSlice _lin_b1 = {0};
    {
        lin_T_RtList v_l = (*(v_lPtr));
        int64_t v_start = v_startIn;
        int64_t v_end = v_endIn;
        if ((v_start < ((int64_t)0))) {
            v_start = ((int64_t)0);
        }
        if ((v_end > (v_l).f_len)) {
            v_end = (v_l).f_len;
        }
        if ((v_start > v_end)) {
            v_start = v_end;
        }
        int64_t v_esz = ((int64_t)((v_l).f_elemSize));
        void * v_ptr = ((void *)(((((uint8_t *)((v_l).f_data))) + ((v_esz * v_start)))));
        _lin_b1 = ((lin_T_RtSlice){ .f_data = v_ptr, .f_len = (v_end - v_start) });
    }
    lin_T_RtSlice _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtSlice lin_slice_sub(lin_T_RtSlice v_s, int64_t v_startIn, int64_t v_endIn, size_t v_elemSize) {
    int64_t v_start = v_startIn;
    int64_t v_end = v_endIn;
    if ((v_start < ((int64_t)0))) {
        v_start = ((int64_t)0);
    }
    if ((v_end > (v_s).f_len)) {
        v_end = (v_s).f_len;
    }
    if ((v_start > v_end)) {
        v_start = v_end;
    }
    lin_T_RtSlice _lin_b1 = {0};
    {
        void * v_ptr = ((void *)(((((uint8_t *)((v_s).f_data))) + ((((int64_t)(v_elemSize)) * v_start)))));
        _lin_b1 = ((lin_T_RtSlice){ .f_data = v_ptr, .f_len = (v_end - v_start) });
    }
    lin_T_RtSlice _lin_ret = _lin_b1;
    return _lin_ret;
}

uint64_t lin_hash_i64(void * v_key) {
    uint64_t _lin_b1 = {0};
    {
        uint64_t v_x = ((uint64_t)0ULL);
        memcpy(((void *)((&(v_x)))), v_key, ((size_t)(((int64_t)sizeof(int64_t)))));
        v_x = (v_x ^ (v_x >> ((int64_t)33)));
        v_x = (v_x * ((uint64_t)0xff51afd7ed558ccdULL));
        v_x = (v_x ^ (v_x >> ((int64_t)33)));
        _lin_b1 = v_x;
    }
    uint64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_eq_i64_ptr(void * v_a, void * v_b) {
    bool _lin_b1 = {0};
    {
        int64_t v_x = ((int64_t)0);
        int64_t v_y = ((int64_t)0);
        memcpy(((void *)((&(v_x)))), v_a, ((size_t)(((int64_t)sizeof(int64_t)))));
        memcpy(((void *)((&(v_y)))), v_b, ((size_t)(((int64_t)sizeof(int64_t)))));
        _lin_b1 = (v_x == v_y);
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

uint64_t lin_hash_str(void * v_key) {
    uint64_t _lin_b1 = {0};
    {
        lin_T_RtString * v_s = ((lin_T_RtString *)(v_key));
        uint64_t v_h = ((uint64_t)14695981039346656037ULL);
        uint8_t * v_p = ((uint8_t *)((v_s)->f_data));
        int64_t v_n = (v_s)->f_len;
        int64_t v_i = ((int64_t)0);
        while ((v_i < v_n)) {
            v_h = (v_h ^ ((uint64_t)(((v_p)[v_i]))));
            v_h = (v_h * ((uint64_t)1099511628211ULL));
            v_i += ((int64_t)1);
        }
        _lin_b1 = v_h;
    }
    uint64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_eq_str_ptr(void * v_a, void * v_b) {
    bool _lin_b1 = {0};
    {
        lin_T_RtString * v_x = ((lin_T_RtString *)(v_a));
        lin_T_RtString * v_y = ((lin_T_RtString *)(v_b));
        if (((v_x)->f_len != (v_y)->f_len)) {
            bool _lin_ret = false;
            return _lin_ret;
        }
        if ((((v_x)->f_len == ((int64_t)0)) || (((int64_t)(uintptr_t)((v_x)->f_data)) == ((int64_t)(uintptr_t)((v_y)->f_data))))) {
            bool _lin_ret = true;
            return _lin_ret;
        }
        uint8_t * v_px = ((uint8_t *)((v_x)->f_data));
        uint8_t * v_py = ((uint8_t *)((v_y)->f_data));
        int64_t v_i = ((int64_t)0);
        while ((v_i < (v_x)->f_len)) {
            if ((((v_px)[v_i]) != ((v_py)[v_i]))) {
                bool _lin_ret = false;
                return _lin_ret;
            }
            v_i += ((int64_t)1);
        }
        _lin_b1 = true;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtMap * lin_map_new_traced2(size_t v_keySizeIn, size_t v_valSize, lin_CF_CFunc_Fn_RawPtr__CVoid__U64 v_hashFn, lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool v_eqFn, int v_keyKind, lin_T_RtTypeDesc * v_keyDesc, int v_valKind, lin_T_RtTypeDesc * v_valDesc) {
    lin_T_RtMap * _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtMap * v_mPtr = ((lin_T_RtMap *)(lin_fn_GcAllocRaw((&(lin_g_gMapDesc)), ((size_t)(((int64_t)sizeof(lin_T_RtMap)))))));
        size_t _lin_b2 = {0};
        if ((((int64_t)(v_keySizeIn)) > ((int64_t)0))) {
            _lin_b2 = v_keySizeIn;
        } else {
            _lin_b2 = ((size_t)(((int64_t)1)));
        }
        size_t v_ksz = _lin_b2;
        (*(v_mPtr)) = ((lin_T_RtMap){ .f_states = ((uint8_t *)NULL), .f_keys = ((uint8_t *)NULL), .f_vals = ((uint8_t *)NULL), .f_len = ((int64_t)0), .f_cap = ((int64_t)0), .f_keySize = v_ksz, .f_valSize = v_valSize, .f_hash = v_hashFn, .f_eq = v_eqFn, .f_keyKind = v_keyKind, .f_keyDesc = v_keyDesc, .f_valKind = v_valKind, .f_valDesc = v_valDesc });
        lin_fn_MapAllocBuckets(v_mPtr, ((int64_t)16));
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = v_mPtr;
    }
    lin_T_RtMap * _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtMap * lin_map_new_traced(size_t v_keySizeIn, size_t v_valSize, lin_CF_CFunc_Fn_RawPtr__CVoid__U64 v_hashFn, lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool v_eqFn, int v_keyKind, int v_valKind, lin_T_RtTypeDesc * v_valDesc) {
    lin_T_RtMap * _lin_ret = lin_map_new_traced2(v_keySizeIn, v_valSize, v_hashFn, v_eqFn, v_keyKind, ((lin_T_RtTypeDesc *)NULL), v_valKind, v_valDesc);
    return _lin_ret;
}

lin_T_RtMap * lin_map_new(size_t v_keySize, size_t v_valSize, lin_CF_CFunc_Fn_RawPtr__CVoid__U64 v_hashFn, lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool v_eqFn) {
    lin_T_RtMap * _lin_ret = lin_map_new_traced(v_keySize, v_valSize, v_hashFn, v_eqFn, lin_c_ELEM_RAW, lin_c_ELEM_RAW, ((lin_T_RtTypeDesc *)NULL));
    return _lin_ret;
}

void lin_map_set(lin_T_RtMap * v_mPtr, void * v_key, void * v_val) {
    {
        lin_T_RtMap v_m = (*(v_mPtr));
        if (((((v_m).f_len + ((int64_t)1)) * ((int64_t)10)) >= ((v_m).f_cap * ((int64_t)7)))) {
            lin_fn_MapRehash(v_mPtr, ((v_m).f_cap * ((int64_t)2)));
            v_m = (*(v_mPtr));
        }
        uint64_t v_mask = ((uint64_t)(((v_m).f_cap - ((int64_t)1))));
        uint64_t v_idx = (((v_m).f_hash)(v_key) & v_mask);
        int64_t v_ksz = ((int64_t)((v_m).f_keySize));
        int64_t v_vsz = ((int64_t)((v_m).f_valSize));
        int64_t v_firstTomb = (-((int64_t)1));
        int64_t v_step = ((int64_t)0);
        while ((v_step < (v_m).f_cap)) {
            int64_t v_slot = ((int64_t)(((v_idx + ((uint64_t)(v_step))) & v_mask)));
            uint8_t v_st = (((v_m).f_states)[v_slot]);
            if ((v_st == ((uint8_t)(((int64_t)0))))) {
                int64_t _lin_b1 = {0};
                if ((v_firstTomb >= ((int64_t)0))) {
                    _lin_b1 = v_firstTomb;
                } else {
                    _lin_b1 = v_slot;
                }
                int64_t v_dst = _lin_b1;
                (((v_m).f_states)[v_dst]) = ((uint8_t)(((int64_t)1)));
                memcpy(((void *)((((v_m).f_keys) + ((v_ksz * v_dst))))), v_key, (v_m).f_keySize);
                if (((v_vsz == ((int64_t)8)) && (!(((v_val) == NULL))))) {
                    (*(((int64_t *)((((v_m).f_vals) + ((((int64_t)8) * v_dst))))))) = (*(((int64_t *)(v_val))));
                } else {
                    if (((v_vsz > ((int64_t)0)) && (!(((v_val) == NULL))))) {
                        memcpy(((void *)((((v_m).f_vals) + ((v_vsz * v_dst))))), v_val, (v_m).f_valSize);
                    }
                }
                (v_m).f_len += ((int64_t)1);
                (*(v_mPtr)) = v_m;
                return;
            }
            if ((v_st == ((uint8_t)(((int64_t)2))))) {
                if ((v_firstTomb < ((int64_t)0))) {
                    v_firstTomb = v_slot;
                }
                v_step += ((int64_t)1);
                continue;
            }
            if (((v_m).f_eq)(((void *)((((v_m).f_keys) + ((v_ksz * v_slot))))), v_key)) {
                if (((v_vsz == ((int64_t)8)) && (!(((v_val) == NULL))))) {
                    (*(((int64_t *)((((v_m).f_vals) + ((((int64_t)8) * v_slot))))))) = (*(((int64_t *)(v_val))));
                } else {
                    if (((v_vsz > ((int64_t)0)) && (!(((v_val) == NULL))))) {
                        memcpy(((void *)((((v_m).f_vals) + ((v_vsz * v_slot))))), v_val, (v_m).f_valSize);
                    }
                }
                return;
            }
            v_step += ((int64_t)1);
        }
        if ((v_firstTomb >= ((int64_t)0))) {
            (((v_m).f_states)[v_firstTomb]) = ((uint8_t)(((int64_t)1)));
            memcpy(((void *)((((v_m).f_keys) + ((v_ksz * v_firstTomb))))), v_key, (v_m).f_keySize);
            if (((v_vsz > ((int64_t)0)) && (!(((v_val) == NULL))))) {
                memcpy(((void *)((((v_m).f_vals) + ((v_vsz * v_firstTomb))))), v_val, (v_m).f_valSize);
            }
            (v_m).f_len += ((int64_t)1);
            (*(v_mPtr)) = v_m;
            lin_fn_MapRehash(v_mPtr, (v_m).f_cap);
        }
    }
}

bool lin_map_get(lin_T_RtMap * v_mPtr, void * v_key, void * v_outVal) {
    int64_t v_slot = lin_fn_MapFind(v_mPtr, v_key);
    if ((v_slot < ((int64_t)0))) {
        bool _lin_ret = false;
        return _lin_ret;
    }
    bool _lin_b1 = {0};
    {
        lin_T_RtMap v_m = (*(v_mPtr));
        int64_t v_vsz = ((int64_t)((v_m).f_valSize));
        if (((v_vsz == ((int64_t)8)) && (!(((v_outVal) == NULL))))) {
            (*(((int64_t *)(v_outVal)))) = (*(((int64_t *)((((v_m).f_vals) + ((((int64_t)8) * v_slot)))))));
        } else {
            if (((v_vsz > ((int64_t)0)) && (!(((v_outVal) == NULL))))) {
                memcpy(v_outVal, ((void *)((((v_m).f_vals) + ((v_vsz * v_slot))))), (v_m).f_valSize);
            }
        }
        _lin_b1 = true;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_map_has(lin_T_RtMap * v_mPtr, void * v_key) {
    bool _lin_ret = (lin_fn_MapFind(v_mPtr, v_key) >= ((int64_t)0));
    return _lin_ret;
}

bool lin_map_delete(lin_T_RtMap * v_mPtr, void * v_key) {
    int64_t v_slot = lin_fn_MapFind(v_mPtr, v_key);
    if ((v_slot < ((int64_t)0))) {
        bool _lin_ret = false;
        return _lin_ret;
    }
    bool _lin_b1 = {0};
    {
        lin_T_RtMap v_m = (*(v_mPtr));
        (((v_m).f_states)[v_slot]) = ((uint8_t)(((int64_t)2)));
        (v_m).f_len -= ((int64_t)1);
        (*(v_mPtr)) = v_m;
        _lin_b1 = true;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

int64_t lin_map_len(lin_T_RtMap * v_mPtr) {
    int64_t _lin_ret = (v_mPtr)->f_len;
    return _lin_ret;
}

int64_t lin_map_cap(lin_T_RtMap * v_mPtr) {
    int64_t _lin_ret = (v_mPtr)->f_cap;
    return _lin_ret;
}

bool lin_map_entry_at(lin_T_RtMap * v_mPtr, int64_t v_idx, void * v_outKey, void * v_outVal) {
    bool _lin_b1 = {0};
    {
        lin_T_RtMap v_m = (*(v_mPtr));
        if (((v_idx < ((int64_t)0)) || (v_idx >= (v_m).f_cap))) {
            bool _lin_ret = false;
            return _lin_ret;
        }
        if (((((v_m).f_states)[v_idx]) != ((uint8_t)(((int64_t)1))))) {
            bool _lin_ret = false;
            return _lin_ret;
        }
        int64_t v_ksz = ((int64_t)((v_m).f_keySize));
        int64_t v_vsz = ((int64_t)((v_m).f_valSize));
        if (((v_ksz > ((int64_t)0)) && (!(((v_outKey) == NULL))))) {
            memcpy(v_outKey, ((void *)((((v_m).f_keys) + ((v_ksz * v_idx))))), (v_m).f_keySize);
        }
        if (((v_vsz > ((int64_t)0)) && (!(((v_outVal) == NULL))))) {
            memcpy(v_outVal, ((void *)((((v_m).f_vals) + ((v_vsz * v_idx))))), (v_m).f_valSize);
        }
        _lin_b1 = true;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

size_t lin_defer_mark(void) {
    size_t _lin_ret = lin_g_gDeferTopOff;
    return _lin_ret;
}

void lin_defer_push(lin_CF_CFunc_Fn_RawPtr__CVoid__Unit v_fn, lin_CF_CFunc_Fn_RawPtr__CVoid__Unit v_trace, void * v_env, size_t v_envSize) {
    {
        if (((lin_g_gDeferBuf) == NULL)) {
            lin_g_gDeferBuf = ((uint8_t *)((lin_g_gDeferInline).data));
            lin_g_gDeferCap = ((size_t)(((int64_t)4096)));
            lin_g_gDeferUsed = ((size_t)(((int64_t)16)));
            lin_g_gDeferTopOff = ((size_t)(((int64_t)0)));
        } else {
            if ((((int64_t)(lin_g_gDeferUsed)) < ((int64_t)16))) {
                lin_g_gDeferUsed = ((size_t)(((int64_t)16)));
            }
        }
        int64_t v_esz = ((int64_t)(v_envSize));
        int64_t v_alignedEnv = ((((v_esz + ((int64_t)15))) / (((int64_t)16))) * ((int64_t)16));
        int64_t v_entrySize = ((int64_t)sizeof(lin_T_RtDeferEntry));
        int64_t v_stride = (v_entrySize + v_alignedEnv);
        int64_t v_usedI = ((int64_t)(lin_g_gDeferUsed));
        int64_t v_capI = ((int64_t)(lin_g_gDeferCap));
        if (((v_usedI + v_stride) > v_capI)) {
            int64_t v_ncap = (v_capI * ((int64_t)2));
            while ((v_ncap < (v_usedI + v_stride))) {
                v_ncap *= ((int64_t)2);
            }
            uint8_t * v_inlinePtr = ((uint8_t *)((lin_g_gDeferInline).data));
            if ((((int64_t)(uintptr_t)(lin_g_gDeferBuf)) == ((int64_t)(uintptr_t)(v_inlinePtr)))) {
                uint8_t * v_nbuf = ((uint8_t *)(calloc(((size_t)(((int64_t)1))), ((size_t)(v_ncap)))));
                if (((v_nbuf) == NULL)) {
                    char * v_errMsg = ((char *)"lin runtime: out of defer stack memory\n");
                    lin_plat_write_stderr(v_errMsg, ((int64_t)(strlen(v_errMsg))), false);
                    abort();
                }
                memcpy(((void *)(v_nbuf)), ((void *)(v_inlinePtr)), lin_g_gDeferUsed);
                lin_g_gDeferBuf = v_nbuf;
            } else {
                uint8_t * v_nbuf = ((uint8_t *)(realloc(((void *)(lin_g_gDeferBuf)), ((size_t)(v_ncap)))));
                if (((v_nbuf) == NULL)) {
                    char * v_errMsg = ((char *)"lin runtime: out of defer stack memory\n");
                    lin_plat_write_stderr(v_errMsg, ((int64_t)(strlen(v_errMsg))), false);
                    abort();
                }
                lin_g_gDeferBuf = v_nbuf;
            }
            lin_g_gDeferCap = ((size_t)(v_ncap));
        }
        size_t v_off = lin_g_gDeferUsed;
        lin_T_RtDeferEntry * v_entryPtr = ((lin_T_RtDeferEntry *)(((lin_g_gDeferBuf) + (((int64_t)(v_off))))));
        (*(v_entryPtr)) = ((lin_T_RtDeferEntry){ .f_fn = v_fn, .f_trace = v_trace, .f_prevTopOff = lin_g_gDeferTopOff, .f_prevUsed = v_off, .f_envSize = v_envSize, .f_pad = ((size_t)(((int64_t)0))) });
        if (((!(((v_env) == NULL))) && (v_esz > ((int64_t)0)))) {
            void * v_dstEnv = ((void *)(((v_entryPtr) + (((int64_t)1)))));
            memcpy(v_dstEnv, v_env, v_envSize);
        }
        lin_g_gDeferTopOff = v_off;
        lin_g_gDeferUsed = ((size_t)((v_usedI + v_stride)));
    }
}

void lin_defer_run_until(size_t v_mark) {
    {
        while (((((int64_t)(lin_g_gDeferTopOff)) != ((int64_t)(v_mark))) && (((int64_t)(lin_g_gDeferTopOff)) != ((int64_t)0)))) {
            size_t v_off = lin_g_gDeferTopOff;
            lin_T_RtDeferEntry v_cur = (*(((lin_T_RtDeferEntry *)(((lin_g_gDeferBuf) + (((int64_t)(v_off))))))));
            void * _lin_b1 = {0};
            if ((((int64_t)((v_cur).f_envSize)) > ((int64_t)0))) {
                _lin_b1 = ((void *)(((((lin_g_gDeferBuf) + (((int64_t)(v_off))))) + (((int64_t)sizeof(lin_T_RtDeferEntry))))));
            } else {
                _lin_b1 = ((void *)NULL);
            }
            void * v_envPtr = _lin_b1;
            lin_g_gDeferTopOff = (v_cur).f_prevTopOff;
            if ((!((((v_cur).f_fn) == NULL)))) {
                ((v_cur).f_fn)(v_envPtr);
            }
            if ((((int64_t)(lin_g_gDeferTopOff)) == ((int64_t)((v_cur).f_prevTopOff)))) {
                lin_g_gDeferUsed = (v_cur).f_prevUsed;
            }
        }
    }
}

size_t lin_rt_defer_used(void) {
    size_t _lin_ret = lin_g_gDeferUsed;
    return _lin_ret;
}

void lin_rt_defer_restore(size_t v_topOff, size_t v_used) {
    {
        lin_g_gDeferTopOff = v_topOff;
        if ((!(((lin_g_gDeferBuf) == NULL)))) {
            size_t _lin_b1 = {0};
            if ((((int64_t)(v_used)) >= ((int64_t)16))) {
                _lin_b1 = v_used;
            } else {
                _lin_b1 = ((size_t)(((int64_t)16)));
            }
            lin_g_gDeferUsed = _lin_b1;
        }
    }
}

void lin_gc_mark(void * v_payload) {
    lin_fn_GcMarkPtr(v_payload);
}

void lin_gc_mark_str(lin_T_RtString v_s) {
    {
        if ((((v_s).f_heap != ((uint8_t)(((int64_t)0)))) && (!((((v_s).f_data) == NULL))))) {
            lin_fn_GcMarkPtr(((void *)((v_s).f_data)));
        }
    }
}

void lin_gc_trace_str(void * v_raw) {
    {
        lin_gc_mark_str((*(((lin_T_RtString *)(v_raw)))));
    }
}

void lin_gc_collect(void) {
    {
        lin_plat_gc_lock();
        if ((((int64_t)(lin_g_gActiveThreads)) == ((int64_t)0))) {
            lin_fn_GcCollectLocked();
        }
        lin_plat_gc_unlock();
    }
}

void * lin_gc_alloc(lin_T_RtTypeDesc * v_desc) {
    void * _lin_b1 = {0};
    {
        int64_t _lin_b2 = {0};
        if ((!(((v_desc) == NULL)))) {
            _lin_b2 = ((int64_t)((v_desc)->f_size));
        } else {
            _lin_b2 = ((int64_t)0);
        }
        int64_t v_sz = _lin_b2;
        if ((v_sz == ((int64_t)0))) {
            v_sz = ((int64_t)1);
        }
        _lin_b1 = lin_fn_GcAllocRaw(v_desc, ((size_t)(v_sz)));
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_gc_shutdown(void) {
    {
        lin_T_RtGcHeader * v_cur = lin_g_gGcHead;
        while ((!(((v_cur) == NULL)))) {
            lin_T_RtGcHeader * v_next = (v_cur)->f_next;
            free(((void *)(v_cur)));
            v_cur = v_next;
        }
        lin_g_gGcHead = ((lin_T_RtGcHeader *)NULL);
        lin_g_gGcLiveBytes = ((size_t)(((int64_t)0)));
        lin_g_gGcLiveCount = ((size_t)(((int64_t)0)));
        lin_fn_DeferCleanupThread();
    }
}

size_t lin_gc_live_objects(void) {
    size_t _lin_ret = lin_g_gGcLiveCount;
    return _lin_ret;
}

int lin_rt_gc_inhibit_get(void) {
    int _lin_ret = lin_g_gGcInhibit;
    return _lin_ret;
}

void lin_rt_gc_inhibit_set(int v_v) {
    {
        lin_g_gGcInhibit = v_v;
    }
}

void * lin_rt_gc_alloc_bytes(size_t v_sz) {
    void * _lin_ret = lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), v_sz);
    return _lin_ret;
}

_Noreturn void lin_os_exit(int64_t v_code) {
    lin_gc_shutdown();
    exit(((int)(v_code)));
}

_Noreturn void lin_panic(lin_T_RtString v_msg) {
    {
        lin_T_RtGcRootFrame * v_savedTop = ((lin_T_RtGcRootFrame *)NULL);
        size_t v_savedDeferTop = ((size_t)(((int64_t)0)));
        size_t v_savedDeferUsed = ((size_t)(((int64_t)0)));
        int v_savedInhibit = ((int)(((int64_t)0)));
        void * v_rf = lin_plat_try_recover_unwind((v_msg).f_data, (v_msg).f_len, (&(v_savedTop)), (&(v_savedDeferTop)), (&(v_savedDeferUsed)), (&(v_savedInhibit)));
        if ((!(((v_rf) == NULL)))) {
            lin_defer_run_until(v_savedDeferTop);
            lin_rt_defer_restore(v_savedDeferTop, v_savedDeferUsed);
            lin_gc_top_frame = v_savedTop;
            lin_g_gGcInhibit = v_savedInhibit;
            lin_plat_recover_longjmp(v_rf);
        }
        if (lin_plat_test_active()) {
            lin_test_fail(v_msg);
        }
        lin_defer_run_until(((size_t)(((int64_t)0))));
        lin_plat_write_panic((v_msg).f_data, (v_msg).f_len);
        lin_gc_shutdown();
        exit(((int)(((int64_t)1))));
    }
}

void lin_assert(bool v_cond, lin_T_RtString v_msg) {
    if ((!(v_cond))) {
        lin_test_fail(v_msg);
    }
}

void lin_assert_eq_i64(int64_t v_actual, int64_t v_expected) {
    if ((v_actual != v_expected)) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"AssertEq failed: actual=%lld, expected=%lld"), ((long long)(v_actual)), ((long long)(v_expected)));
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_eq_f64(double v_actual, double v_expected) {
    if ((v_actual != v_expected)) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"AssertEq failed: actual=%g, expected=%g"), v_actual, v_expected);
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_eq_bool(bool v_actual, bool v_expected) {
    if ((v_actual != v_expected)) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            char * _lin_b1 = {0};
            if (v_actual) {
                _lin_b1 = ((char *)"true");
            } else {
                _lin_b1 = ((char *)"false");
            }
            char * v_astr = _lin_b1;
            char * _lin_b2 = {0};
            if (v_expected) {
                _lin_b2 = ((char *)"true");
            } else {
                _lin_b2 = ((char *)"false");
            }
            char * v_estr = _lin_b2;
            snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"AssertEq failed: actual=%s, expected=%s"), v_astr, v_estr);
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_eq_str(lin_T_RtString v_actual, lin_T_RtString v_expected) {
    if ((!(lin_fn_RtStrEq(v_actual, v_expected)))) {
        {
            lin_Arr_CChar_512 v_buf = ((lin_Arr_CChar_512){0});
            char * v_p = ((char *)((v_buf).data));
            int _lin_b1 = {0};
            if (((v_actual).f_len > ((int64_t)180))) {
                _lin_b1 = ((int)(((int64_t)180)));
            } else {
                _lin_b1 = ((int)((v_actual).f_len));
            }
            int v_alen = _lin_b1;
            int _lin_b2 = {0};
            if (((v_expected).f_len > ((int64_t)180))) {
                _lin_b2 = ((int)(((int64_t)180)));
            } else {
                _lin_b2 = ((int)((v_expected).f_len));
            }
            int v_elen = _lin_b2;
            char * _lin_b3 = {0};
            if ((!((((v_actual).f_data) == NULL)))) {
                _lin_b3 = (v_actual).f_data;
            } else {
                _lin_b3 = ((char *)"");
            }
            char * v_ap = _lin_b3;
            char * _lin_b4 = {0};
            if ((!((((v_expected).f_data) == NULL)))) {
                _lin_b4 = (v_expected).f_data;
            } else {
                _lin_b4 = ((char *)"");
            }
            char * v_ep = _lin_b4;
            snprintf(v_p, ((size_t)(((int64_t)512))), ((char *)"AssertEq failed: actual=\"%.*s\", expected=\"%.*s\""), v_alen, v_ap, v_elen, v_ep);
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_ne_i64(int64_t v_actual, int64_t v_expected) {
    if ((v_actual == v_expected)) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"AssertNe failed: both equal %lld"), ((long long)(v_actual)));
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_ne_f64(double v_actual, double v_expected) {
    if ((v_actual == v_expected)) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"AssertNe failed: both equal %g"), v_actual);
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_ne_bool(bool v_actual, bool v_expected) {
    if ((v_actual == v_expected)) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            char * _lin_b1 = {0};
            if (v_actual) {
                _lin_b1 = ((char *)"true");
            } else {
                _lin_b1 = ((char *)"false");
            }
            char * v_astr = _lin_b1;
            snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"AssertNe failed: both equal %s"), v_astr);
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_ne_str(lin_T_RtString v_actual, lin_T_RtString v_expected) {
    if (lin_fn_RtStrEq(v_actual, v_expected)) {
        {
            lin_Arr_CChar_512 v_buf = ((lin_Arr_CChar_512){0});
            char * v_p = ((char *)((v_buf).data));
            int _lin_b1 = {0};
            if (((v_actual).f_len > ((int64_t)200))) {
                _lin_b1 = ((int)(((int64_t)200)));
            } else {
                _lin_b1 = ((int)((v_actual).f_len));
            }
            int v_alen = _lin_b1;
            char * _lin_b2 = {0};
            if ((!((((v_actual).f_data) == NULL)))) {
                _lin_b2 = (v_actual).f_data;
            } else {
                _lin_b2 = ((char *)"");
            }
            char * v_ap = _lin_b2;
            snprintf(v_p, ((size_t)(((int64_t)512))), ((char *)"AssertNe failed: both equal \"%.*s\""), v_alen, v_ap);
            lin_fn_TestFailCstr(v_p);
        }
    }
}

lin_T_RtString lin_test_temp_dir(lin_T_RtString v_testName) {
    lin_T_RtString _lin_b1 = {0};
    {
        if (((v_testName).f_len < ((int64_t)0))) {
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        lin_g_gTestTmpSeq += ((int64_t)1);
        lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
        char * v_p = ((char *)((v_buf).data));
        int64_t v_len = ((int64_t)(snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)".lin/tmp/t_%lld"), ((long long)(lin_g_gTestTmpSeq)))));
        char * v_heap = lin_fn_GcAllocRawBytes((v_len + ((int64_t)1)));
        memcpy(((void *)(v_heap)), ((void *)(v_p)), ((size_t)((v_len + ((int64_t)1)))));
        lin_T_RtString v_dir = lin_fn_RtStrHeap(v_heap, v_len);
        lin_os_mkdir_all(v_dir);
        _lin_b1 = v_dir;
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_bench_keep(void * v_p) {
    {
        lin_g_gBenchSink = v_p;
        __asm__ volatile("" : : : "memory");
        (void)0;
    }
}

void lin_plat_gc_lock(void) {
    {
        pthread_once(((void *)(((uint64_t *)((lin_g_gUnixGcOnce).data)))), ((lin_CF_CFunc_Fn__Unit)lin_fn_UnixInitGcMutex));
        pthread_mutex_lock(((void *)(((uint64_t *)((lin_g_gUnixGcMutex).data)))));
    }
}

void lin_plat_gc_unlock(void) {
    {
        pthread_mutex_unlock(((void *)(((uint64_t *)((lin_g_gUnixGcMutex).data)))));
    }
}

void lin_plat_write_stdout(char * v_data, int64_t v_len, bool v_nl) {
    lin_fn_UnixWriteFdRaw(((int)(((int64_t)1))), v_data, v_len, v_nl);
}

void lin_plat_write_stderr(char * v_data, int64_t v_len, bool v_nl) {
    lin_fn_UnixWriteFdRaw(((int)(((int64_t)2))), v_data, v_len, v_nl);
}

void lin_plat_write_panic(char * v_data, int64_t v_len) {
    {
        char * v_prefix = ((char *)"panic: ");
        lin_plat_write_stderr(v_prefix, ((int64_t)7), false);
        lin_plat_write_stderr(v_data, v_len, true);
    }
}

void lin_plat_flush_stdout(void) {
    {
        fflush(((void *)NULL));
    }
}

void lin_os_write_stdout(lin_T_RtString v_s) {
    {
        lin_plat_write_stdout((v_s).f_data, (v_s).f_len, false);
        fflush(((void *)NULL));
    }
}

lin_T_RtString lin_os_read_stdin_line(void) {
    lin_T_RtString _lin_b1 = {0};
    {
        int64_t v_cap = ((int64_t)128);
        int64_t v_len = ((int64_t)0);
        uint8_t * v_buf = ((uint8_t *)(calloc(((size_t)(((int64_t)1))), ((size_t)(v_cap)))));
        if (((v_buf) == NULL)) {
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        uint8_t v_b = ((uint8_t)(((int64_t)0)));
        while (lin_fn_PlatReadStdinByte((&(v_b)))) {
            if (((v_len + ((int64_t)1)) >= v_cap)) {
                int64_t v_ncap = (v_cap * ((int64_t)2));
                uint8_t * v_nbuf = ((uint8_t *)(realloc(((void *)(v_buf)), ((size_t)(v_ncap)))));
                if (((v_nbuf) == NULL)) {
                    break;
                }
                v_buf = v_nbuf;
                v_cap = v_ncap;
            }
            ((v_buf)[v_len]) = v_b;
            v_len += ((int64_t)1);
            if ((v_b == ((uint8_t)(((int64_t)10))))) {
                break;
            }
        }
        lin_T_RtString v_out = lin_str_from_bytes(v_buf, v_len);
        free(((void *)(v_buf)));
        _lin_b1 = v_out;
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_os_read_stdin_bytes(int64_t v_n) {
    if ((v_n <= ((int64_t)0))) {
        lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
        return _lin_ret;
    }
    lin_T_RtString _lin_b1 = {0};
    {
        fflush(((void *)NULL));
        uint8_t * v_buf = ((uint8_t *)(calloc(((size_t)(((int64_t)1))), ((size_t)(v_n)))));
        if (((v_buf) == NULL)) {
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        int64_t v_got = lin_fn_PlatReadStdinExact(v_buf, v_n);
        lin_T_RtString v_out = lin_str_from_bytes(v_buf, v_got);
        free(((void *)(v_buf)));
        _lin_b1 = v_out;
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_set_args(int v_argc, char * * v_argv) {
    {
        lin_g_gArgc = v_argc;
        lin_g_gArgv = v_argv;
    }
    lin_fn_PlatInitConsoleUtf8();
}

lin_T_RtList * lin_os_args(void) {
    lin_T_RtList * _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        int64_t _lin_b2 = {0};
        if ((((int64_t)(lin_g_gArgc)) > ((int64_t)0))) {
            _lin_b2 = ((int64_t)(lin_g_gArgc));
        } else {
            _lin_b2 = ((int64_t)1);
        }
        int64_t v_cap = _lin_b2;
        lin_T_RtList * v_out = lin_list_new_traced(((size_t)(((int64_t)sizeof(lin_T_RtString)))), v_cap, lin_c_ELEM_STR, ((lin_T_RtTypeDesc *)NULL));
        int64_t v_i = ((int64_t)0);
        while ((v_i < ((int64_t)(lin_g_gArgc)))) {
            char * v_argPtr = ((lin_g_gArgv)[v_i]);
            lin_T_RtString v_s = lin_str_from_cstr(((uint8_t *)(v_argPtr)));
            lin_fn_ListPushRtString(v_out, v_s);
            v_i += ((int64_t)1);
        }
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = v_out;
    }
    lin_T_RtList * _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_os_env(lin_T_RtString v_name) {
    lin_T_RtString _lin_b1 = {0};
    {
        uint8_t * v_cname = lin_str_to_cstr(v_name);
        char * v_val = getenv(((char *)(v_cname)));
        free(((void *)(v_cname)));
        _lin_b1 = lin_str_from_cstr(((uint8_t *)(v_val)));
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_os_read_file(lin_T_RtString v_path) {
    lin_T_RtString _lin_b1 = {0};
    {
        uint8_t * v_cpath = lin_str_to_cstr(v_path);
        void * v_fp = fopen(((char *)(v_cpath)), ((char *)"rb"));
        free(((void *)(v_cpath)));
        if (((v_fp) == NULL)) {
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        fseek(v_fp, ((long)(((int64_t)0))), ((int)(((int64_t)2))));
        int64_t v_sz = ((int64_t)(ftell(v_fp)));
        fseek(v_fp, ((long)(((int64_t)0))), ((int)(((int64_t)0))));
        if ((v_sz <= ((int64_t)0))) {
            fclose(v_fp);
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        uint8_t * v_tmp = ((uint8_t *)(calloc(((size_t)(((int64_t)1))), ((size_t)(v_sz)))));
        if (((v_tmp) == NULL)) {
            fclose(v_fp);
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        int64_t v_n = ((int64_t)(fread(((void *)(v_tmp)), ((size_t)(((int64_t)1))), ((size_t)(v_sz)), v_fp)));
        fclose(v_fp);
        lin_T_RtString v_out = lin_str_from_bytes(v_tmp, v_n);
        free(((void *)(v_tmp)));
        _lin_b1 = v_out;
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_os_write_file(lin_T_RtString v_path, lin_T_RtString v_content) {
    bool _lin_b1 = {0};
    {
        uint8_t * v_cpath = lin_str_to_cstr(v_path);
        void * v_fp = fopen(((char *)(v_cpath)), ((char *)"wb"));
        free(((void *)(v_cpath)));
        if (((v_fp) == NULL)) {
            bool _lin_ret = false;
            return _lin_ret;
        }
        bool v_ok = true;
        if ((((v_content).f_len > ((int64_t)0)) && (!((((v_content).f_data) == NULL))))) {
            int64_t v_n = ((int64_t)(fwrite(((void *)((v_content).f_data)), ((size_t)(((int64_t)1))), ((size_t)((v_content).f_len)), v_fp)));
            v_ok = (v_n == (v_content).f_len);
        }
        fclose(v_fp);
        _lin_b1 = v_ok;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

void * lin_fs_open(lin_T_RtString v_path, lin_T_RtString v_mode) {
    void * _lin_b1 = {0};
    {
        uint8_t * v_cpath = lin_str_to_cstr(v_path);
        uint8_t * v_cmode = lin_str_to_cstr(v_mode);
        void * v_fp = fopen(((char *)(v_cpath)), ((char *)(v_cmode)));
        free(((void *)(v_cpath)));
        free(((void *)(v_cmode)));
        _lin_b1 = v_fp;
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

int64_t lin_fs_write(void * v_fp, lin_T_RtString v_content) {
    if (((v_fp) == NULL)) {
        int64_t _lin_ret = (-((int64_t)1));
        return _lin_ret;
    }
    if ((((v_content).f_len <= ((int64_t)0)) || (((v_content).f_data) == NULL))) {
        int64_t _lin_ret = ((int64_t)0);
        return _lin_ret;
    }
    int64_t _lin_b1 = {0};
    {
        _lin_b1 = ((int64_t)(fwrite(((void *)((v_content).f_data)), ((size_t)(((int64_t)1))), ((size_t)((v_content).f_len)), v_fp)));
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_fs_read_chunk(void * v_fp, int64_t v_cap) {
    if ((((v_fp) == NULL) || (v_cap <= ((int64_t)0)))) {
        lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
        return _lin_ret;
    }
    lin_T_RtString _lin_b1 = {0};
    {
        uint8_t * v_buf = ((uint8_t *)(calloc(((size_t)(((int64_t)1))), ((size_t)(v_cap)))));
        if (((v_buf) == NULL)) {
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        int64_t v_n = ((int64_t)(fread(((void *)(v_buf)), ((size_t)(((int64_t)1))), ((size_t)(v_cap)), v_fp)));
        lin_T_RtString _lin_b2 = {0};
        if ((v_n > ((int64_t)0))) {
            _lin_b2 = lin_str_from_bytes(v_buf, v_n);
        } else {
            _lin_b2 = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
        }
        lin_T_RtString v_out = _lin_b2;
        free(((void *)(v_buf)));
        _lin_b1 = v_out;
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_fs_close(void * v_fp) {
    {
        if ((!(((v_fp) == NULL)))) {
            fclose(v_fp);
        }
    }
}

bool lin_os_is_dir(lin_T_RtString v_path) {
    bool _lin_b1 = {0};
    {
        uint8_t * v_cpath = lin_str_to_cstr(v_path);
        void * v_d = opendir(((char *)(v_cpath)));
        free(((void *)(v_cpath)));
        if ((!(((v_d) == NULL)))) {
            closedir(v_d);
            bool _lin_ret = true;
            return _lin_ret;
        }
        _lin_b1 = false;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtList * lin_os_list_dir(lin_T_RtString v_dir) {
    lin_T_RtList * _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtList * v_out = lin_list_new_traced(((size_t)(((int64_t)sizeof(lin_T_RtString)))), ((int64_t)8), lin_c_ELEM_STR, ((lin_T_RtTypeDesc *)NULL));
        uint8_t * v_cdir = lin_str_to_cstr(v_dir);
        void * v_d = opendir(((char *)(v_cdir)));
        free(((void *)(v_cdir)));
        if ((!(((v_d) == NULL)))) {
            while (true) {
                void * v_ent = readdir(v_d);
                if (((v_ent) == NULL)) {
                    break;
                }
                char * v_dName = ((char *)(((((uint8_t *)(v_ent))) + (lin_fn_UnixDirentNameOff()))));
                if ((!(lin_fn_IsDotOrDotDot(v_dName)))) {
                    lin_fn_ListPushRtString(v_out, lin_str_from_cstr(((uint8_t *)(v_dName))));
                }
            }
            closedir(v_d);
        }
        if (((v_out)->f_len > ((int64_t)1))) {
            lin_fn_PlatSortRtStrings(((lin_T_RtString *)((v_out)->f_data)), (v_out)->f_len);
        }
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = v_out;
    }
    lin_T_RtList * _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_os_mkdir_all(lin_T_RtString v_dir) {
    if (((v_dir).f_len <= ((int64_t)0))) {
        bool _lin_ret = false;
        return _lin_ret;
    }
    {
        uint8_t * v_buf = lin_str_to_cstr(v_dir);
        int64_t v_n = (v_dir).f_len;
        int64_t v_i = ((int64_t)1);
        while ((v_i < v_n)) {
            uint8_t v_ch = ((v_buf)[v_i]);
            if (((v_ch == ((uint8_t)47u)) || (v_ch == ((uint8_t)92u)))) {
                if ((!(((v_i == ((int64_t)2)) && (((v_buf)[((int64_t)1)]) == ((uint8_t)58u)))))) {
                    ((v_buf)[v_i]) = ((uint8_t)(((int64_t)0)));
                    lin_fn_PlatMkdirSingle(((char *)(v_buf)));
                    ((v_buf)[v_i]) = v_ch;
                }
            }
            v_i += ((int64_t)1);
        }
        lin_fn_PlatMkdirSingle(((char *)(v_buf)));
        free(((void *)(v_buf)));
    }
    bool _lin_ret = lin_os_is_dir(v_dir);
    return _lin_ret;
}

bool lin_os_remove(lin_T_RtString v_path) {
    bool _lin_b1 = {0};
    {
        uint8_t * v_cpath = lin_str_to_cstr(v_path);
        bool v_ok = (remove(((char *)(v_cpath))) == ((int)(((int64_t)0))));
        free(((void *)(v_cpath)));
        _lin_b1 = v_ok;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

int64_t lin_os_now_nanos(void) {
    int64_t _lin_b1 = {0};
    {
        lin_Arr_I64_2 v_ts = ((lin_Arr_I64_2){0});
        clock_gettime(((int)(((int64_t)1))), ((int64_t *)((v_ts).data)));
        _lin_b1 = ((((v_ts).data[((int64_t)0)]) * ((int64_t)1000000000)) + ((v_ts).data[((int64_t)1)]));
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

int64_t lin_os_run_cmd(lin_T_RtString v_cmd) {
    int64_t _lin_b1 = {0};
    {
        uint8_t * v_ccmd = lin_str_to_cstr(v_cmd);
        int64_t v_rc = ((int64_t)(system(((char *)(v_ccmd)))));
        free(((void *)(v_ccmd)));
        if ((v_rc < ((int64_t)0))) {
            int64_t _lin_ret = (-((int64_t)1));
            return _lin_ret;
        }
        int64_t v_sig = (v_rc & ((int64_t)0x7F));
        if ((v_sig != ((int64_t)0))) {
            int64_t _lin_ret = (((int64_t)128) + v_sig);
            return _lin_ret;
        }
        _lin_b1 = ((v_rc >> ((int64_t)8)) & ((int64_t)0xFF));
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_os_host_os(void) {
    lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)"linux"), ((int64_t)5));
    return _lin_ret;
}

lin_T_RtString lin_os_host_arch(void) {
    lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)"aarch64"), ((int64_t)7));
    return _lin_ret;
}

void lin_bench_run(char * v_name, lin_CF_CFunc_Fn__Unit v_fn) {
    {
        (v_fn)();
        int64_t v_iters = ((int64_t)1);
        int64_t v_elapsed = ((int64_t)0);
        while (true) {
            int64_t v_t0 = lin_os_now_nanos();
            int64_t v_i = ((int64_t)0);
            while ((v_i < v_iters)) {
                (v_fn)();
                v_i += ((int64_t)1);
            }
            v_elapsed = (lin_os_now_nanos() - v_t0);
            if (((v_elapsed >= ((int64_t)200000000)) || (v_iters >= ((int64_t)100000000)))) {
                break;
            }
            v_iters *= ((int64_t)2);
        }
        if ((v_elapsed <= ((int64_t)0))) {
            v_elapsed = ((int64_t)1);
        }
        int64_t v_nsPerOp = ((v_elapsed) / (v_iters));
        printf(((char *)"BENCH %-32s %10lld ops %10lld ns/op\n"), v_name, ((long long)(v_iters)), ((long long)(v_nsPerOp)));
        fflush(((void *)NULL));
    }
}

void lin_bench_iter(lin_T_RtString v_name, int64_t v_bytesPerOp, lin_CF_CFunc_Fn_RawPtr__CVoid__Unit v_fn, void * v_env) {
    {
        (v_fn)(v_env);
        int64_t v_iters = ((int64_t)1);
        int64_t v_elapsed = ((int64_t)0);
        while (true) {
            int64_t v_t0 = lin_os_now_nanos();
            int64_t v_i = ((int64_t)0);
            while ((v_i < v_iters)) {
                (v_fn)(v_env);
                v_i += ((int64_t)1);
            }
            v_elapsed = (lin_os_now_nanos() - v_t0);
            if (((v_elapsed >= ((int64_t)200000000)) || (v_iters >= ((int64_t)100000000)))) {
                break;
            }
            v_iters *= ((int64_t)2);
        }
        if ((v_elapsed <= ((int64_t)0))) {
            v_elapsed = ((int64_t)1);
        }
        int64_t v_nsPerOp = ((v_elapsed) / (v_iters));
        int _lin_b1 = {0};
        if (((v_name).f_len > ((int64_t)0))) {
            _lin_b1 = ((int)((v_name).f_len));
        } else {
            _lin_b1 = ((int)(((int64_t)0)));
        }
        int v_nLen = _lin_b1;
        char * _lin_b2 = {0};
        if ((!((((v_name).f_data) == NULL)))) {
            _lin_b2 = (v_name).f_data;
        } else {
            _lin_b2 = ((char *)"");
        }
        char * v_nPtr = _lin_b2;
        if ((v_bytesPerOp > ((int64_t)0))) {
            double v_mbPerSec = (((((double)(v_bytesPerOp)) * ((double)(v_iters))) * ((double)1000000000.0)) / (((double)1048576.0) * ((double)(v_elapsed))));
            printf(((char *)"BENCH %-32.*s %10lld ops %10lld ns/op %8.1f MB/s\n"), v_nLen, v_nPtr, ((long long)(v_iters)), ((long long)(v_nsPerOp)), v_mbPerSec);
        } else {
            printf(((char *)"BENCH %-32.*s %10lld ops %10lld ns/op\n"), v_nLen, v_nPtr, ((long long)(v_iters)), ((long long)(v_nsPerOp)));
        }
        fflush(((void *)NULL));
    }
}

void * lin_plat_mutex_create(void) {
    void * _lin_b1 = {0};
    {
        void * v_m = calloc(((size_t)(((int64_t)1))), ((size_t)(((int64_t)64))));
        if ((!(((v_m) == NULL)))) {
            pthread_mutex_init(v_m, ((void *)NULL));
        }
        _lin_b1 = v_m;
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_plat_mutex_lock(void * v_m) {
    {
        if ((!(((v_m) == NULL)))) {
            pthread_mutex_lock(v_m);
        }
    }
}

void lin_plat_mutex_unlock(void * v_m) {
    {
        if ((!(((v_m) == NULL)))) {
            pthread_mutex_unlock(v_m);
        }
    }
}

void * lin_plat_chan_create(void) {
    void * _lin_b1 = {0};
    {
        lin_T_RtUnixChanSync * v_s = ((lin_T_RtUnixChanSync *)(calloc(((size_t)(((int64_t)1))), ((size_t)(((int64_t)sizeof(lin_T_RtUnixChanSync)))))));
        if ((!(((v_s) == NULL)))) {
            pthread_mutex_init(((void *)((&((v_s)->f_mu)))), ((void *)NULL));
            pthread_cond_init(((void *)((&((v_s)->f_notEmpty)))), ((void *)NULL));
            pthread_cond_init(((void *)((&((v_s)->f_notFull)))), ((void *)NULL));
        }
        _lin_b1 = ((void *)(v_s));
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_plat_chan_lock(void * v_s) {
    {
        lin_T_RtUnixChanSync * v_p = ((lin_T_RtUnixChanSync *)(v_s));
        pthread_mutex_lock(((void *)((&((v_p)->f_mu)))));
    }
}

void lin_plat_chan_unlock(void * v_s) {
    {
        lin_T_RtUnixChanSync * v_p = ((lin_T_RtUnixChanSync *)(v_s));
        pthread_mutex_unlock(((void *)((&((v_p)->f_mu)))));
    }
}

void lin_plat_chan_wait_not_empty(void * v_s) {
    {
        lin_T_RtUnixChanSync * v_p = ((lin_T_RtUnixChanSync *)(v_s));
        pthread_cond_wait(((void *)((&((v_p)->f_notEmpty)))), ((void *)((&((v_p)->f_mu)))));
    }
}

void lin_plat_chan_wait_not_full(void * v_s) {
    {
        lin_T_RtUnixChanSync * v_p = ((lin_T_RtUnixChanSync *)(v_s));
        pthread_cond_wait(((void *)((&((v_p)->f_notFull)))), ((void *)((&((v_p)->f_mu)))));
    }
}

void lin_plat_chan_signal_not_empty(void * v_s) {
    {
        lin_T_RtUnixChanSync * v_p = ((lin_T_RtUnixChanSync *)(v_s));
        pthread_cond_signal(((void *)((&((v_p)->f_notEmpty)))));
    }
}

void lin_plat_chan_signal_not_full(void * v_s) {
    {
        lin_T_RtUnixChanSync * v_p = ((lin_T_RtUnixChanSync *)(v_s));
        pthread_cond_signal(((void *)((&((v_p)->f_notFull)))));
    }
}

void lin_plat_chan_broadcast_all(void * v_s) {
    {
        lin_T_RtUnixChanSync * v_p = ((lin_T_RtUnixChanSync *)(v_s));
        pthread_cond_broadcast(((void *)((&((v_p)->f_notEmpty)))));
        pthread_cond_broadcast(((void *)((&((v_p)->f_notFull)))));
    }
}

void * lin_plat_cond_create(void) {
    void * _lin_b1 = {0};
    {
        void * v_c = calloc(((size_t)(((int64_t)1))), ((size_t)(((int64_t)64))));
        if ((!(((v_c) == NULL)))) {
            pthread_cond_init(v_c, ((void *)NULL));
        }
        _lin_b1 = v_c;
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_plat_cond_wait(void * v_c, void * v_lock) {
    {
        if (((!(((v_c) == NULL))) && (!(((v_lock) == NULL))))) {
            pthread_cond_wait(v_c, v_lock);
        }
    }
}

void lin_plat_cond_signal(void * v_c) {
    {
        if ((!(((v_c) == NULL)))) {
            pthread_cond_signal(v_c);
        }
    }
}

void * lin_plat_thread_spawn(void * v_taskPtr) {
    void * _lin_b1 = {0};
    {
        void * v_tid = ((void *)NULL);
        int v_rc = pthread_create((&(v_tid)), ((void *)NULL), ((lin_CF_CFunc_Fn_RawPtr__CVoid__RawPtr__CVoid)lin_fn_UnixThreadEntry), v_taskPtr);
        if ((v_rc != ((int)(((int64_t)0))))) {
            void * _lin_ret = ((void *)NULL);
            return _lin_ret;
        }
        _lin_b1 = v_tid;
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_plat_thread_join(void * v_handle) {
    {
        if ((!(((v_handle) == NULL)))) {
            pthread_join(v_handle, ((void * *)NULL));
        }
    }
}

lin_T_RtString lin_str_concat(lin_T_RtString v_a, lin_T_RtString v_b) {
    lin_T_RtString _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        int64_t v_total = ((v_a).f_len + (v_b).f_len);
        char * v_buf = lin_fn_GcAllocRawBytes((v_total + ((int64_t)1)));
        if (((v_a).f_len > ((int64_t)0))) {
            memcpy(((void *)(v_buf)), ((void *)((v_a).f_data)), ((size_t)((v_a).f_len)));
        }
        if (((v_b).f_len > ((int64_t)0))) {
            memcpy(((void *)(((v_buf) + ((v_a).f_len)))), ((void *)((v_b).f_data)), ((size_t)((v_b).f_len)));
        }
        ((v_buf)[v_total]) = ((char)(((int64_t)0)));
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = lin_fn_RtStrHeap(v_buf, v_total);
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

uint8_t lin_str_byte_at(lin_T_RtString v_s, int64_t v_idx) {
    uint8_t _lin_b1 = {0};
    {
        if (((v_idx < ((int64_t)0)) || (v_idx >= (v_s).f_len))) {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            int v_n = snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"string index %lld out of bounds (len %lld)"), ((long long)(v_idx)), ((long long)((v_s).f_len)));
            lin_panic(lin_fn_RtStrLit(v_p, ((int64_t)(v_n))));
        }
        _lin_b1 = ((((uint8_t *)((v_s).f_data)))[v_idx]);
    }
    uint8_t _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_str_slice(lin_T_RtString v_s, int64_t v_startIn, int64_t v_endIn) {
    int64_t v_start = v_startIn;
    int64_t v_end = v_endIn;
    if ((v_start < ((int64_t)0))) {
        v_start = ((int64_t)0);
    }
    if ((v_end > (v_s).f_len)) {
        v_end = (v_s).f_len;
    }
    if ((v_start > v_end)) {
        v_start = v_end;
    }
    int64_t v_n = (v_end - v_start);
    if ((v_n == ((int64_t)0))) {
        lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
        return _lin_ret;
    }
    lin_T_RtString _lin_b1 = {0};
    {
        if (((v_s).f_heap == ((uint8_t)(((int64_t)0))))) {
            lin_T_RtString _lin_ret = lin_fn_RtStrLit((((v_s).f_data) + (v_start)), v_n);
            return _lin_ret;
        }
        char * v_buf = lin_fn_GcAllocRawBytes((v_n + ((int64_t)1)));
        memcpy(((void *)(v_buf)), ((void *)((((v_s).f_data) + (v_start)))), ((size_t)(v_n)));
        ((v_buf)[v_n]) = ((char)(((int64_t)0)));
        _lin_b1 = lin_fn_RtStrHeap(v_buf, v_n);
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_str_contains(lin_T_RtString v_s, lin_T_RtString v_sub) {
    if (((v_sub).f_len == ((int64_t)0))) {
        bool _lin_ret = true;
        return _lin_ret;
    }
    if (((v_sub).f_len > (v_s).f_len)) {
        bool _lin_ret = false;
        return _lin_ret;
    }
    bool _lin_b1 = {0};
    {
        int64_t v_i = ((int64_t)0);
        while ((v_i <= ((v_s).f_len - (v_sub).f_len))) {
            if ((memcmp(((void *)((((v_s).f_data) + (v_i)))), ((void *)((v_sub).f_data)), ((size_t)((v_sub).f_len))) == ((int)(((int64_t)0))))) {
                bool _lin_ret = true;
                return _lin_ret;
            }
            v_i += ((int64_t)1);
        }
        _lin_b1 = false;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_i64_to_str(int64_t v_n) {
    lin_T_RtString _lin_b1 = {0};
    {
        lin_Arr_CChar_32 v_tmp = ((lin_Arr_CChar_32){0});
        char * v_p = ((char *)((v_tmp).data));
        int64_t v_len = ((int64_t)(snprintf(v_p, ((size_t)(((int64_t)32))), ((char *)"%lld"), ((long long)(v_n)))));
        char * v_buf = lin_fn_GcAllocRawBytes((v_len + ((int64_t)1)));
        memcpy(((void *)(v_buf)), ((void *)(v_p)), ((size_t)((v_len + ((int64_t)1)))));
        _lin_b1 = lin_fn_RtStrHeap(v_buf, v_len);
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

void * lin_raw_alloc(int64_t v_bytes) {
    int64_t _lin_b1 = {0};
    if ((v_bytes <= ((int64_t)0))) {
        _lin_b1 = ((int64_t)1);
    } else {
        _lin_b1 = v_bytes;
    }
    int64_t v_sz = _lin_b1;
    void * _lin_ret = calloc(((size_t)(((int64_t)1))), ((size_t)(v_sz)));
    return _lin_ret;
}

void lin_raw_free(void * v_ptr) {
    free(v_ptr);
}

uint8_t * lin_str_as_raw_ptr(lin_T_RtString v_s) {
    uint8_t * _lin_ret = ((uint8_t *)((v_s).f_data));
    return _lin_ret;
}

uint8_t * lin_str_to_cstr(lin_T_RtString v_s) {
    int64_t _lin_b1 = {0};
    if (((v_s).f_len > ((int64_t)0))) {
        _lin_b1 = (v_s).f_len;
    } else {
        _lin_b1 = ((int64_t)0);
    }
    int64_t v_n = _lin_b1;
    uint8_t * _lin_b2 = {0};
    {
        uint8_t * v_buf = ((uint8_t *)(calloc(((size_t)(((int64_t)1))), ((size_t)((v_n + ((int64_t)1)))))));
        if (((v_buf) == NULL)) {
            char * v_msg = ((char *)"lin runtime: out of memory in ToCString\n");
            lin_plat_write_stderr(v_msg, ((int64_t)(strlen(v_msg))), false);
            abort();
        }
        if (((v_n > ((int64_t)0)) && (!((((v_s).f_data) == NULL))))) {
            memcpy(((void *)(v_buf)), ((void *)((v_s).f_data)), ((size_t)(v_n)));
        }
        ((v_buf)[v_n]) = ((uint8_t)(((int64_t)0)));
        _lin_b2 = v_buf;
    }
    uint8_t * _lin_ret = _lin_b2;
    return _lin_ret;
}

lin_T_RtString lin_str_from_cstr(uint8_t * v_p) {
    if (((v_p) == NULL)) {
        lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
        return _lin_ret;
    }
    lin_T_RtString _lin_b1 = {0};
    {
        int64_t v_len = ((int64_t)(strlen(((char *)(v_p)))));
        _lin_b1 = lin_str_from_bytes(v_p, v_len);
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_str_from_bytes(uint8_t * v_p, int64_t v_len) {
    if ((((v_p) == NULL) || (v_len <= ((int64_t)0)))) {
        lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
        return _lin_ret;
    }
    lin_T_RtString _lin_b1 = {0};
    {
        char * v_buf = lin_fn_GcAllocRawBytes((v_len + ((int64_t)1)));
        memcpy(((void *)(v_buf)), ((void *)(v_p)), ((size_t)(v_len)));
        ((v_buf)[v_len]) = ((char)(((int64_t)0)));
        _lin_b1 = lin_fn_RtStrHeap(v_buf, v_len);
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtStringBuilder * lin_sb_new(void) {
    lin_T_RtStringBuilder * _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtStringBuilder * v_sb = ((lin_T_RtStringBuilder *)(lin_fn_GcAllocRaw((&(lin_g_gSbDesc)), ((size_t)(((int64_t)sizeof(lin_T_RtStringBuilder)))))));
        int64_t v_cap = ((int64_t)32);
        char * v_data = lin_fn_GcAllocRawBytes(v_cap);
        (*(v_sb)) = ((lin_T_RtStringBuilder){ .f_data = v_data, .f_len = ((int64_t)0), .f_cap = v_cap });
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = v_sb;
    }
    lin_T_RtStringBuilder * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_sb_append(lin_T_RtStringBuilder * v_sbPtr, lin_T_RtString v_s) {
    if (((v_s).f_len <= ((int64_t)0))) {
        return;
    }
    {
        lin_fn_SbGrow(v_sbPtr, (v_s).f_len);
        lin_T_RtStringBuilder v_sb = (*(v_sbPtr));
        memcpy(((void *)((((v_sb).f_data) + ((v_sb).f_len)))), ((void *)((v_s).f_data)), ((size_t)((v_s).f_len)));
        (v_sb).f_len += (v_s).f_len;
        (*(v_sbPtr)) = v_sb;
    }
}

void lin_sb_append_i64(lin_T_RtStringBuilder * v_sbPtr, int64_t v_n) {
    {
        lin_Arr_CChar_32 v_tmp = ((lin_Arr_CChar_32){0});
        char * v_p = ((char *)((v_tmp).data));
        int64_t v_len = ((int64_t)(snprintf(v_p, ((size_t)(((int64_t)32))), ((char *)"%lld"), ((long long)(v_n)))));
        lin_fn_SbAppendCstrLen(v_sbPtr, v_p, v_len);
    }
}

void lin_sb_append_u64(lin_T_RtStringBuilder * v_sbPtr, uint64_t v_n) {
    {
        lin_Arr_CChar_32 v_tmp = ((lin_Arr_CChar_32){0});
        char * v_p = ((char *)((v_tmp).data));
        int64_t v_len = ((int64_t)(snprintf(v_p, ((size_t)(((int64_t)32))), ((char *)"%llu"), ((unsigned long long)(v_n)))));
        lin_fn_SbAppendCstrLen(v_sbPtr, v_p, v_len);
    }
}

void lin_sb_append_f64(lin_T_RtStringBuilder * v_sbPtr, double v_v) {
    {
        lin_Arr_CChar_64 v_tmp = ((lin_Arr_CChar_64){0});
        char * v_p = ((char *)((v_tmp).data));
        int64_t v_len = ((int64_t)(snprintf(v_p, ((size_t)(((int64_t)64))), ((char *)"%.15g"), v_v)));
        lin_fn_SbAppendCstrLen(v_sbPtr, v_p, v_len);
    }
}

void lin_sb_append_bool(lin_T_RtStringBuilder * v_sbPtr, bool v_b) {
    if (v_b) {
        lin_fn_SbAppendCstrLen(v_sbPtr, ((char *)"true"), ((int64_t)4));
    } else {
        lin_fn_SbAppendCstrLen(v_sbPtr, ((char *)"false"), ((int64_t)5));
    }
}

void lin_sb_append_char(lin_T_RtStringBuilder * v_sbPtr, uint32_t v_c) {
    {
        lin_fn_SbGrow(v_sbPtr, ((int64_t)1));
        lin_T_RtStringBuilder v_sb = (*(v_sbPtr));
        (((v_sb).f_data)[(v_sb).f_len]) = ((char)(((uint8_t)(v_c))));
        (v_sb).f_len += ((int64_t)1);
        (*(v_sbPtr)) = v_sb;
    }
}

void lin_sb_append_rune(lin_T_RtStringBuilder * v_sbPtr, uint32_t v_cp) {
    {
        lin_Arr_CChar_4 v_buf = ((lin_Arr_CChar_4){0});
        char * v_p = ((char *)((v_buf).data));
        uint64_t v_v = ((uint64_t)(v_cp));
        int64_t v_len = ((int64_t)0);
        if ((v_v <= ((uint64_t)0x7FULL))) {
            (*(v_p)) = ((char)(((uint8_t)(v_v))));
            v_len = ((int64_t)1);
        } else {
            if ((v_v <= ((uint64_t)0x7FFULL))) {
                ((v_p)[((int64_t)0)]) = ((char)(((uint8_t)((((uint64_t)0xC0ULL) | (v_v >> ((int64_t)6)))))));
                ((v_p)[((int64_t)1)]) = ((char)(((uint8_t)((((uint64_t)0x80ULL) | (v_v & ((uint64_t)0x3FULL)))))));
                v_len = ((int64_t)2);
            } else {
                if ((v_v <= ((uint64_t)0xFFFFULL))) {
                    ((v_p)[((int64_t)0)]) = ((char)(((uint8_t)((((uint64_t)0xE0ULL) | (v_v >> ((int64_t)12)))))));
                    ((v_p)[((int64_t)1)]) = ((char)(((uint8_t)((((uint64_t)0x80ULL) | ((v_v >> ((int64_t)6)) & ((uint64_t)0x3FULL)))))));
                    ((v_p)[((int64_t)2)]) = ((char)(((uint8_t)((((uint64_t)0x80ULL) | (v_v & ((uint64_t)0x3FULL)))))));
                    v_len = ((int64_t)3);
                } else {
                    if ((v_v <= ((uint64_t)0x10FFFFULL))) {
                        ((v_p)[((int64_t)0)]) = ((char)(((uint8_t)((((uint64_t)0xF0ULL) | (v_v >> ((int64_t)18)))))));
                        ((v_p)[((int64_t)1)]) = ((char)(((uint8_t)((((uint64_t)0x80ULL) | ((v_v >> ((int64_t)12)) & ((uint64_t)0x3FULL)))))));
                        ((v_p)[((int64_t)2)]) = ((char)(((uint8_t)((((uint64_t)0x80ULL) | ((v_v >> ((int64_t)6)) & ((uint64_t)0x3FULL)))))));
                        ((v_p)[((int64_t)3)]) = ((char)(((uint8_t)((((uint64_t)0x80ULL) | (v_v & ((uint64_t)0x3FULL)))))));
                        v_len = ((int64_t)4);
                    } else {
                        (*(v_p)) = ((char)(((int64_t)63)));
                        v_len = ((int64_t)1);
                    }
                }
            }
        }
        lin_fn_SbAppendCstrLen(v_sbPtr, v_p, v_len);
    }
}

int64_t lin_sb_len(lin_T_RtStringBuilder * v_sbPtr) {
    int64_t _lin_ret = (v_sbPtr)->f_len;
    return _lin_ret;
}

lin_T_RtString lin_sb_build(lin_T_RtStringBuilder * v_sbPtr) {
    lin_T_RtString _lin_b1 = {0};
    {
        lin_T_RtStringBuilder v_sb = (*(v_sbPtr));
        char * v_buf = lin_fn_GcAllocRawBytes(((v_sb).f_len + ((int64_t)1)));
        if (((v_sb).f_len > ((int64_t)0))) {
            memcpy(((void *)(v_buf)), ((void *)((v_sb).f_data)), ((size_t)((v_sb).f_len)));
        }
        ((v_buf)[(v_sb).f_len]) = ((char)(((int64_t)0)));
        _lin_b1 = lin_fn_RtStrHeap(v_buf, (v_sb).f_len);
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_print_i64(int64_t v_v, bool v_nl) {
    {
        if (v_nl) {
            printf(((char *)"%lld\n"), ((long long)(v_v)));
        } else {
            printf(((char *)"%lld"), ((long long)(v_v)));
        }
    }
}

void lin_print_u64(uint64_t v_v, bool v_nl) {
    {
        if (v_nl) {
            printf(((char *)"%llu\n"), ((unsigned long long)(v_v)));
        } else {
            printf(((char *)"%llu"), ((unsigned long long)(v_v)));
        }
    }
}

void lin_print_f64(double v_v, bool v_nl) {
    {
        if (v_nl) {
            printf(((char *)"%g\n"), v_v);
        } else {
            printf(((char *)"%g"), v_v);
        }
    }
}

void lin_print_bool(bool v_v, bool v_nl) {
    {
        if (v_v) {
            lin_plat_write_stdout(((char *)"true"), ((int64_t)4), v_nl);
        } else {
            lin_plat_write_stdout(((char *)"false"), ((int64_t)5), v_nl);
        }
    }
}

void lin_print_char(uint32_t v_v, bool v_nl) {
    {
        if ((((int64_t)(v_v)) < ((int64_t)0x80))) {
            if (v_nl) {
                printf(((char *)"%c\n"), ((int)(v_v)));
            } else {
                printf(((char *)"%c"), ((int)(v_v)));
            }
        } else {
            if (v_nl) {
                printf(((char *)"\\u{%X}\n"), ((unsigned int)(v_v)));
            } else {
                printf(((char *)"\\u{%X}"), ((unsigned int)(v_v)));
            }
        }
    }
}

void lin_print_str(lin_T_RtString v_s, bool v_nl) {
    lin_plat_write_stdout((v_s).f_data, (v_s).f_len, v_nl);
}

lin_T_RtMutex * lin_mutex_new_traced(size_t v_valSizeIn, void * v_initVal, int v_valKind, lin_T_RtTypeDesc * v_valDesc) {
    lin_T_RtMutex * _lin_b1 = {0};
    {
        size_t _lin_b2 = {0};
        if ((((int64_t)(v_valSizeIn)) > ((int64_t)0))) {
            _lin_b2 = v_valSizeIn;
        } else {
            _lin_b2 = ((size_t)(((int64_t)1)));
        }
        size_t v_vsz = _lin_b2;
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtMutex * v_mPtr = ((lin_T_RtMutex *)(lin_fn_GcAllocRaw((&(lin_g_gMutexDesc)), ((size_t)(((int64_t)sizeof(lin_T_RtMutex)))))));
        void * v_valBuf = lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), v_vsz);
        if ((!(((v_initVal) == NULL)))) {
            memcpy(v_valBuf, v_initVal, v_vsz);
        }
        void * v_osLock = lin_plat_mutex_create();
        (*(v_mPtr)) = ((lin_T_RtMutex){ .f_val = v_valBuf, .f_valSize = v_vsz, .f_valKind = v_valKind, .f_valDesc = v_valDesc, .f_osLock = v_osLock });
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = v_mPtr;
    }
    lin_T_RtMutex * _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtMutex * lin_mutex_new(void) {
    lin_T_RtMutex * _lin_ret = lin_mutex_new_traced(((size_t)(((int64_t)1))), ((void *)NULL), lin_c_ELEM_RAW, ((lin_T_RtTypeDesc *)NULL));
    return _lin_ret;
}

void * lin_mutex_val_ptr(lin_T_RtMutex * v_mPtr) {
    void * _lin_ret = (v_mPtr)->f_val;
    return _lin_ret;
}

void lin_mutex_lock(lin_T_RtMutex * v_mPtr) {
    lin_plat_mutex_lock((v_mPtr)->f_osLock);
}

void lin_mutex_unlock(lin_T_RtMutex * v_mPtr) {
    lin_plat_mutex_unlock((v_mPtr)->f_osLock);
}

lin_T_RtChannel * lin_chan_new_traced(size_t v_elemSizeIn, int64_t v_capIn, int v_elemKind, lin_T_RtTypeDesc * v_elemDesc) {
    int64_t _lin_b1 = {0};
    if ((v_capIn <= ((int64_t)0))) {
        _lin_b1 = ((int64_t)1);
    } else {
        _lin_b1 = v_capIn;
    }
    int64_t v_cap = _lin_b1;
    size_t _lin_b2 = {0};
    if ((((int64_t)(v_elemSizeIn)) <= ((int64_t)0))) {
        _lin_b2 = ((size_t)(((int64_t)1)));
    } else {
        _lin_b2 = v_elemSizeIn;
    }
    size_t v_esz = _lin_b2;
    lin_T_RtChannel * _lin_b3 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtChannel * v_chPtr = ((lin_T_RtChannel *)(lin_fn_GcAllocRaw((&(lin_g_gChanDesc)), ((size_t)(((int64_t)sizeof(lin_T_RtChannel)))))));
        uint8_t * v_buf = ((uint8_t *)(lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)((((int64_t)(v_esz)) * v_cap))))));
        void * v_osSync = lin_plat_chan_create();
        (*(v_chPtr)) = ((lin_T_RtChannel){ .f_buf = v_buf, .f_cap = v_cap, .f_head = ((int64_t)0), .f_count = ((int64_t)0), .f_elemSize = v_esz, .f_elemKind = v_elemKind, .f_elemDesc = v_elemDesc, .f_closed = false, .f_osSync = v_osSync, .f_waiters = ((lin_T_RtChanWaitNode *)NULL) });
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b3 = v_chPtr;
    }
    lin_T_RtChannel * _lin_ret = _lin_b3;
    return _lin_ret;
}

bool lin_chan_send_res(lin_T_RtChannel * v_chPtr, void * v_val) {
    bool _lin_b1 = {0};
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        while (((!((v_chPtr)->f_closed)) && ((v_chPtr)->f_count >= (v_chPtr)->f_cap))) {
            lin_plat_chan_wait_not_full(v_osSync);
        }
        lin_T_RtChannel v_ch = (*(v_chPtr));
        if ((v_ch).f_closed) {
            lin_plat_chan_unlock(v_osSync);
            bool _lin_ret = false;
            return _lin_ret;
        }
        int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
        int64_t v_tail = ((((v_ch).f_head + (v_ch).f_count)) % ((v_ch).f_cap));
        memcpy(((void *)((((v_ch).f_buf) + ((v_esz * v_tail))))), v_val, (v_ch).f_elemSize);
        (v_ch).f_count += ((int64_t)1);
        (*(v_chPtr)) = v_ch;
        lin_plat_chan_signal_not_empty(v_osSync);
        lin_fn_NotifyChanWaiters(v_chPtr);
        lin_plat_chan_unlock(v_osSync);
        _lin_b1 = true;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

int lin_chan_try_send(lin_T_RtChannel * v_chPtr, void * v_val) {
    int _lin_b1 = {0};
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        lin_T_RtChannel v_ch = (*(v_chPtr));
        if ((v_ch).f_closed) {
            lin_plat_chan_unlock(v_osSync);
            int _lin_ret = ((int)(((int64_t)2)));
            return _lin_ret;
        }
        if (((v_ch).f_count >= (v_ch).f_cap)) {
            lin_plat_chan_unlock(v_osSync);
            int _lin_ret = ((int)(((int64_t)1)));
            return _lin_ret;
        }
        int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
        int64_t v_tail = ((((v_ch).f_head + (v_ch).f_count)) % ((v_ch).f_cap));
        memcpy(((void *)((((v_ch).f_buf) + ((v_esz * v_tail))))), v_val, (v_ch).f_elemSize);
        (v_ch).f_count += ((int64_t)1);
        (*(v_chPtr)) = v_ch;
        lin_plat_chan_signal_not_empty(v_osSync);
        lin_fn_NotifyChanWaiters(v_chPtr);
        lin_plat_chan_unlock(v_osSync);
        _lin_b1 = ((int)(((int64_t)0)));
    }
    int _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_chan_recv(lin_T_RtChannel * v_chPtr, void * v_outVal) {
    bool _lin_b1 = {0};
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        while ((((v_chPtr)->f_count == ((int64_t)0)) && (!((v_chPtr)->f_closed)))) {
            lin_plat_chan_wait_not_empty(v_osSync);
        }
        lin_T_RtChannel v_ch = (*(v_chPtr));
        if (((v_ch).f_count == ((int64_t)0))) {
            memset(v_outVal, ((int)(((int64_t)0))), (v_ch).f_elemSize);
            lin_plat_chan_unlock(v_osSync);
            bool _lin_ret = false;
            return _lin_ret;
        }
        int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
        memcpy(v_outVal, ((void *)((((v_ch).f_buf) + ((v_esz * (v_ch).f_head))))), (v_ch).f_elemSize);
        (v_ch).f_head = ((((v_ch).f_head + ((int64_t)1))) % ((v_ch).f_cap));
        (v_ch).f_count -= ((int64_t)1);
        (*(v_chPtr)) = v_ch;
        lin_plat_chan_signal_not_full(v_osSync);
        lin_fn_NotifyChanWaiters(v_chPtr);
        lin_plat_chan_unlock(v_osSync);
        _lin_b1 = true;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

int lin_chan_try_recv(lin_T_RtChannel * v_chPtr, void * v_outVal) {
    int _lin_b1 = {0};
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        lin_T_RtChannel v_ch = (*(v_chPtr));
        if (((v_ch).f_count == ((int64_t)0))) {
            memset(v_outVal, ((int)(((int64_t)0))), (v_ch).f_elemSize);
            bool v_isCl = (v_ch).f_closed;
            lin_plat_chan_unlock(v_osSync);
            int _lin_b2 = {0};
            if (v_isCl) {
                _lin_b2 = ((int)(((int64_t)2)));
            } else {
                _lin_b2 = ((int)(((int64_t)1)));
            }
            int _lin_ret = _lin_b2;
            return _lin_ret;
        }
        int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
        memcpy(v_outVal, ((void *)((((v_ch).f_buf) + ((v_esz * (v_ch).f_head))))), (v_ch).f_elemSize);
        (v_ch).f_head = ((((v_ch).f_head + ((int64_t)1))) % ((v_ch).f_cap));
        (v_ch).f_count -= ((int64_t)1);
        (*(v_chPtr)) = v_ch;
        lin_plat_chan_signal_not_full(v_osSync);
        lin_fn_NotifyChanWaiters(v_chPtr);
        lin_plat_chan_unlock(v_osSync);
        _lin_b1 = ((int)(((int64_t)0)));
    }
    int _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_chan_close(lin_T_RtChannel * v_chPtr) {
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        if ((!((v_chPtr)->f_closed))) {
            (v_chPtr)->f_closed = true;
            lin_plat_chan_broadcast_all(v_osSync);
            lin_fn_NotifyChanWaiters(v_chPtr);
        }
        lin_plat_chan_unlock(v_osSync);
    }
}

int64_t lin_chan_len(lin_T_RtChannel * v_chPtr) {
    int64_t _lin_b1 = {0};
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        int64_t v_n = (v_chPtr)->f_count;
        lin_plat_chan_unlock(v_osSync);
        _lin_b1 = v_n;
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

int64_t lin_chan_cap(lin_T_RtChannel * v_chPtr) {
    int64_t _lin_b1 = {0};
    {
        _lin_b1 = (v_chPtr)->f_cap;
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_chan_is_closed(lin_T_RtChannel * v_chPtr) {
    bool _lin_b1 = {0};
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        bool v_c = (v_chPtr)->f_closed;
        lin_plat_chan_unlock(v_osSync);
        _lin_b1 = v_c;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

int64_t lin_chan_select(lin_T_RtSelectCase * v_casesPtr, int64_t v_count, bool v_hasDefault, bool * v_outOk) {
    int64_t _lin_b1 = {0};
    {
        if (((v_count <= ((int64_t)0)) || ((v_casesPtr) == NULL))) {
            if ((!(((v_outOk) == NULL)))) {
                (*(v_outOk)) = false;
            }
            if (v_hasDefault) {
                int64_t _lin_ret = (-((int64_t)1));
                return _lin_ret;
            }
            lin_T_RtSelectSignal * v_sig = lin_fn_EnsureSelectSignal();
            lin_plat_mutex_lock((v_sig)->f_lock);
            (v_sig)->f_notified = false;
            while ((!((v_sig)->f_notified))) {
                lin_plat_cond_wait((v_sig)->f_cond, (v_sig)->f_lock);
            }
            lin_plat_mutex_unlock((v_sig)->f_lock);
            int64_t _lin_ret = (-((int64_t)1));
            return _lin_ret;
        }
        if ((v_count <= ((int64_t)64))) {
            lin_Arr_RawPtr__RtChannel_64 v_uniqBuf = ((lin_Arr_RawPtr__RtChannel_64){0});
            lin_Arr_RtChanWaitNode_64 v_waitBuf = ((lin_Arr_RtChanWaitNode_64){0});
            int64_t _lin_ret = lin_fn_SelectRunWithBufs(v_casesPtr, v_count, v_hasDefault, v_outOk, ((lin_T_RtChannel * *)((v_uniqBuf).data)), ((lin_T_RtChanWaitNode *)((v_waitBuf).data)));
            return _lin_ret;
        }
        lin_T_RtChannel * * v_uniqHeap = ((lin_T_RtChannel * *)(calloc(((size_t)(v_count)), ((size_t)(((int64_t)sizeof(lin_T_RtChannel *)))))));
        lin_T_RtChanWaitNode * v_waitHeap = ((lin_T_RtChanWaitNode *)(calloc(((size_t)(v_count)), ((size_t)(((int64_t)sizeof(lin_T_RtChanWaitNode)))))));
        int64_t v_res = lin_fn_SelectRunWithBufs(v_casesPtr, v_count, v_hasDefault, v_outOk, v_uniqHeap, v_waitHeap);
        free(((void *)(v_uniqHeap)));
        free(((void *)(v_waitHeap)));
        _lin_b1 = v_res;
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_rt_task_run_and_cleanup(void * v_rawTask) {
    {
        lin_T_RtTask * v_tPtr = ((lin_T_RtTask *)(v_rawTask));
        lin_gc_top_frame = ((lin_T_RtGcRootFrame *)NULL);
        lin_fn_DeferResetThread();
        lin_g_gGcInhibit = ((int)(((int64_t)0)));
        lin_T_RtString v_errMsg = lin_fn_RtStrLit(((char *)NULL), ((int64_t)0));
        bool v_ok = lin_recover_run(((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_LinTaskRecoverTramp), v_rawTask, (&(v_errMsg)));
        if ((!(v_ok))) {
            (v_tPtr)->f_panicked = true;
            (v_tPtr)->f_panicMsg = v_errMsg;
        }
        lin_fn_DeferCleanupThread();
        lin_plat_gc_lock();
        lin_g_gActiveThreads -= ((int)(((int64_t)1)));
        lin_plat_gc_unlock();
    }
}

lin_T_RtTask * lin_task_spawn_traced(lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Unit v_fn, void * v_env, size_t v_resSizeIn, int v_resKind, lin_T_RtTypeDesc * v_resDesc) {
    lin_T_RtTask * _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtTask * v_tPtr = ((lin_T_RtTask *)(lin_fn_GcAllocRaw((&(lin_g_gTaskDesc)), ((size_t)(((int64_t)sizeof(lin_T_RtTask)))))));
        void * v_resPtr = ((void *)NULL);
        if ((((int64_t)(v_resSizeIn)) > ((int64_t)0))) {
            v_resPtr = lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), v_resSizeIn);
        }
        (*(v_tPtr)) = ((lin_T_RtTask){ .f_fn = v_fn, .f_env = v_env, .f_res = v_resPtr, .f_resSize = v_resSizeIn, .f_resKind = v_resKind, .f_resDesc = v_resDesc, .f_panicked = false, .f_panicMsg = lin_fn_RtStrLit(((char *)NULL), ((int64_t)0)), .f_joined = false, .f_osThread = ((void *)NULL) });
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        lin_plat_gc_lock();
        lin_g_gActiveThreads += ((int)(((int64_t)1)));
        lin_plat_gc_unlock();
        void * v_handle = lin_plat_thread_spawn(((void *)(v_tPtr)));
        if (((v_handle) == NULL)) {
            lin_plat_gc_lock();
            lin_g_gActiveThreads -= ((int)(((int64_t)1)));
            lin_plat_gc_unlock();
            char * v_msg = ((char *)"lin runtime: thread spawn failed\n");
            lin_plat_write_stderr(v_msg, ((int64_t)(strlen(v_msg))), false);
            exit(((int)(((int64_t)1))));
        }
        (v_tPtr)->f_osThread = v_handle;
        _lin_b1 = v_tPtr;
    }
    lin_T_RtTask * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_task_join_val(lin_T_RtTask * v_tPtr, void * v_outRes) {
    if (((v_tPtr) == NULL)) {
        return;
    }
    {
        if ((!((v_tPtr)->f_joined))) {
            void * v_handle = (v_tPtr)->f_osThread;
            (v_tPtr)->f_joined = true;
            (v_tPtr)->f_osThread = ((void *)NULL);
            lin_plat_thread_join(v_handle);
        }
        lin_T_RtTask v_t = (*(v_tPtr));
        if ((v_t).f_panicked) {
            lin_panic((v_t).f_panicMsg);
        }
        if ((((!(((v_outRes) == NULL))) && (!((((v_t).f_res) == NULL)))) && (((int64_t)((v_t).f_resSize)) > ((int64_t)0)))) {
            memcpy(v_outRes, (v_t).f_res, (v_t).f_resSize);
        }
    }
}

static void lin_fn_GcMarkPtr(void * v_payload) {
    {
        if (((v_payload) == NULL)) {
            return;
        }
        lin_T_RtGcHeader * v_hdrPtr = ((((lin_T_RtGcHeader *)(v_payload))) - (((int64_t)1)));
        lin_T_RtGcHeader v_hdr = (*(v_hdrPtr));
        if (((v_hdr).f_marked != ((uint8_t)(((int64_t)0))))) {
            return;
        }
        (v_hdr).f_marked = ((uint8_t)(((int64_t)1)));
        (*(v_hdrPtr)) = v_hdr;
        if ((((v_hdr).f_desc) == NULL)) {
            return;
        }
        lin_T_RtTypeDesc v_d = (*((v_hdr).f_desc));
        if ((!((((v_d).f_trace) == NULL)))) {
            ((v_d).f_trace)(v_payload);
        }
        uint8_t * v_base = ((uint8_t *)(v_payload));
        int64_t v_i = ((int64_t)0);
        int64_t v_pcnt = ((int64_t)((v_d).f_ptrCount));
        while ((v_i < v_pcnt)) {
            int64_t v_off = ((int64_t)((((v_d).f_ptrOffsets)[v_i])));
            void * v_child = ((void *)NULL);
            memcpy(((void *)((&(v_child)))), ((void *)(((v_base) + (v_off)))), ((size_t)(((int64_t)sizeof(void *)))));
            lin_fn_GcMarkPtr(v_child);
            v_i += ((int64_t)1);
        }
    }
}

static void lin_fn_GcMarkElem(uint8_t * v_elem, int v_kind, lin_T_RtTypeDesc * v_desc) {
    {
        if ((v_kind == lin_c_ELEM_PTR)) {
            void * v_child = ((void *)NULL);
            memcpy(((void *)((&(v_child)))), ((void *)(v_elem)), ((size_t)(((int64_t)sizeof(void *)))));
            lin_fn_GcMarkPtr(v_child);
        } else {
            if ((v_kind == lin_c_ELEM_STR)) {
                lin_T_RtString v_s = ((lin_T_RtString){ .f_data = ((char *)NULL), .f_len = ((int64_t)0), .f_heap = ((uint8_t)0) });
                memcpy(((void *)((&(v_s)))), ((void *)(v_elem)), ((size_t)(((int64_t)sizeof(lin_T_RtString)))));
                lin_gc_mark_str(v_s);
            } else {
                if (((v_kind == lin_c_ELEM_STRUCT) && (!(((v_desc) == NULL))))) {
                    lin_T_RtTypeDesc v_d = (*(v_desc));
                    if ((!((((v_d).f_trace) == NULL)))) {
                        ((v_d).f_trace)(((void *)(v_elem)));
                    }
                    int64_t v_i = ((int64_t)0);
                    int64_t v_pcnt = ((int64_t)((v_d).f_ptrCount));
                    while ((v_i < v_pcnt)) {
                        int64_t v_off = ((int64_t)((((v_d).f_ptrOffsets)[v_i])));
                        void * v_child = ((void *)NULL);
                        memcpy(((void *)((&(v_child)))), ((void *)(((v_elem) + (v_off)))), ((size_t)(((int64_t)sizeof(void *)))));
                        lin_fn_GcMarkPtr(v_child);
                        v_i += ((int64_t)1);
                    }
                }
            }
        }
    }
}

static void * lin_fn_GcAllocRaw(lin_T_RtTypeDesc * v_desc, size_t v_payloadSize) {
    void * _lin_b1 = {0};
    {
        bool v_needLock = (((int64_t)(lin_g_gActiveThreads)) != ((int64_t)0));
        if (v_needLock) {
            lin_plat_gc_lock();
        }
        int64_t v_psz = ((int64_t)(v_payloadSize));
        if (((((((int64_t)(lin_g_gGcLiveBytes)) + v_psz) >= ((int64_t)(lin_g_gGcThreshold))) && (((int64_t)(lin_g_gActiveThreads)) == ((int64_t)0))) && (((int64_t)(lin_g_gGcInhibit)) == ((int64_t)0)))) {
            lin_fn_GcCollectLocked();
        }
        size_t v_total = ((size_t)((((int64_t)sizeof(lin_T_RtGcHeader)) + v_psz)));
        lin_T_RtGcHeader * v_hdrPtr = ((lin_T_RtGcHeader *)(calloc(((size_t)(((int64_t)1))), v_total)));
        if (((v_hdrPtr) == NULL)) {
            if (v_needLock) {
                lin_plat_gc_unlock();
            }
            char * v_msg = ((char *)"lin runtime: out of memory\n");
            lin_plat_write_stderr(v_msg, ((int64_t)(strlen(v_msg))), false);
            abort();
        }
        (*(v_hdrPtr)) = ((lin_T_RtGcHeader){ .f_next = lin_g_gGcHead, .f_desc = v_desc, .f_marked = ((uint8_t)(((int64_t)0))) });
        lin_g_gGcHead = v_hdrPtr;
        lin_g_gGcLiveBytes = ((size_t)((((int64_t)(lin_g_gGcLiveBytes)) + v_psz)));
        lin_g_gGcLiveCount = ((size_t)((((int64_t)(lin_g_gGcLiveCount)) + ((int64_t)1))));
        if (v_needLock) {
            lin_plat_gc_unlock();
        }
        _lin_b1 = ((void *)(((v_hdrPtr) + (((int64_t)1)))));
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

static lin_T_RtString lin_fn_RtStrLit(char * v_p, int64_t v_len) {
    lin_T_RtString _lin_ret = ((lin_T_RtString){ .f_data = v_p, .f_len = v_len, .f_heap = ((uint8_t)0) });
    return _lin_ret;
}

static void lin_fn_MapAllocBuckets(lin_T_RtMap * v_mPtr, int64_t v_cap) {
    {
        (v_mPtr)->f_cap = v_cap;
        (v_mPtr)->f_states = ((uint8_t *)(lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)(v_cap)))));
        (v_mPtr)->f_keys = ((uint8_t *)(lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)((((int64_t)((v_mPtr)->f_keySize)) * v_cap))))));
        if ((((int64_t)((v_mPtr)->f_valSize)) > ((int64_t)0))) {
            (v_mPtr)->f_vals = ((uint8_t *)(lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)((((int64_t)((v_mPtr)->f_valSize)) * v_cap))))));
        } else {
            (v_mPtr)->f_vals = ((uint8_t *)NULL);
        }
    }
}

static void lin_fn_MapRehash(lin_T_RtMap * v_mPtr, int64_t v_newCap) {
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtMap v_m = (*(v_mPtr));
        uint8_t * v_oldStates = (v_m).f_states;
        uint8_t * v_oldKeys = (v_m).f_keys;
        uint8_t * v_oldVals = (v_m).f_vals;
        int64_t v_oldCap = (v_m).f_cap;
        int64_t v_ksz = ((int64_t)((v_m).f_keySize));
        int64_t v_vsz = ((int64_t)((v_m).f_valSize));
        lin_fn_MapAllocBuckets(v_mPtr, v_newCap);
        v_m = (*(v_mPtr));
        (v_m).f_len = ((int64_t)0);
        (*(v_mPtr)) = v_m;
        int64_t v_i = ((int64_t)0);
        while ((v_i < v_oldCap)) {
            if ((((v_oldStates)[v_i]) == ((uint8_t)(((int64_t)1))))) {
                void * v_k = ((void *)(((v_oldKeys) + ((v_ksz * v_i)))));
                void * _lin_b1 = {0};
                if ((v_vsz > ((int64_t)0))) {
                    _lin_b1 = ((void *)(((v_oldVals) + ((v_vsz * v_i)))));
                } else {
                    _lin_b1 = ((void *)NULL);
                }
                void * v_v = _lin_b1;
                lin_map_set(v_mPtr, v_k, v_v);
            }
            v_i += ((int64_t)1);
        }
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
    }
}

static int64_t lin_fn_MapFind(lin_T_RtMap * v_mPtr, void * v_key) {
    int64_t _lin_b1 = {0};
    {
        lin_T_RtMap v_m = (*(v_mPtr));
        uint64_t v_mask = ((uint64_t)(((v_m).f_cap - ((int64_t)1))));
        uint64_t v_idx = (((v_m).f_hash)(v_key) & v_mask);
        int64_t v_ksz = ((int64_t)((v_m).f_keySize));
        int64_t v_step = ((int64_t)0);
        while ((v_step < (v_m).f_cap)) {
            int64_t v_slot = ((int64_t)(((v_idx + ((uint64_t)(v_step))) & v_mask)));
            uint8_t v_st = (((v_m).f_states)[v_slot]);
            if ((v_st == ((uint8_t)(((int64_t)0))))) {
                int64_t _lin_ret = (-((int64_t)1));
                return _lin_ret;
            }
            if (((v_st == ((uint8_t)(((int64_t)1)))) && ((v_m).f_eq)(((void *)((((v_m).f_keys) + ((v_ksz * v_slot))))), v_key))) {
                int64_t _lin_ret = v_slot;
                return _lin_ret;
            }
            v_step += ((int64_t)1);
        }
        _lin_b1 = (-((int64_t)1));
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

static void lin_fn_GcCollectLocked(void) {
    {
        lin_T_RtGcRootFrame * v_fPtr = lin_gc_top_frame;
        while ((!(((v_fPtr) == NULL)))) {
            lin_T_RtGcRootFrame v_f = (*(v_fPtr));
            if (((!((((v_f).f_tracedFn) == NULL))) && (!((((v_f).f_tracedAddr) == NULL))))) {
                ((v_f).f_tracedFn)((v_f).f_tracedAddr);
            }
            int64_t v_i = ((int64_t)0);
            int64_t v_cnt = ((int64_t)((v_f).f_count));
            while ((v_i < v_cnt)) {
                void * * v_slotPtr = (((v_f).f_slots)[v_i]);
                if ((!(((v_slotPtr) == NULL)))) {
                    lin_fn_GcMarkPtr((*(v_slotPtr)));
                }
                v_i += ((int64_t)1);
            }
            v_fPtr = (v_f).f_prev;
        }
        lin_fn_DeferMarkGcEntries();
        lin_T_RtGcHeader * v_prev = ((lin_T_RtGcHeader *)NULL);
        lin_T_RtGcHeader * v_cur = lin_g_gGcHead;
        int64_t v_keptBytes = ((int64_t)0);
        int64_t v_keptCount = ((int64_t)0);
        while ((!(((v_cur) == NULL)))) {
            lin_T_RtGcHeader v_hdr = (*(v_cur));
            lin_T_RtGcHeader * v_nxt = (v_hdr).f_next;
            if (((v_hdr).f_marked == ((uint8_t)(((int64_t)0))))) {
                if (((v_prev) == NULL)) {
                    lin_g_gGcHead = v_nxt;
                } else {
                    (v_prev)->f_next = v_nxt;
                }
                free(((void *)(v_cur)));
            } else {
                (v_cur)->f_marked = ((uint8_t)(((int64_t)0)));
                if ((!((((v_hdr).f_desc) == NULL)))) {
                    v_keptBytes += ((int64_t)(((v_hdr).f_desc)->f_size));
                }
                v_keptCount += ((int64_t)1);
                v_prev = v_cur;
            }
            v_cur = v_nxt;
        }
        lin_g_gGcLiveBytes = ((size_t)(v_keptBytes));
        lin_g_gGcLiveCount = ((size_t)(v_keptCount));
        int64_t v_nextThreshold = (v_keptBytes * ((int64_t)2));
        if ((v_nextThreshold < (((int64_t)512) * ((int64_t)1024)))) {
            v_nextThreshold = (((int64_t)512) * ((int64_t)1024));
        }
        lin_g_gGcThreshold = ((size_t)(v_nextThreshold));
    }
}

static void lin_fn_DeferCleanupThread(void) {
    {
        uint8_t * v_inlinePtr = ((uint8_t *)((lin_g_gDeferInline).data));
        if (((!(((lin_g_gDeferBuf) == NULL))) && (((int64_t)(uintptr_t)(lin_g_gDeferBuf)) != ((int64_t)(uintptr_t)(v_inlinePtr))))) {
            free(((void *)(lin_g_gDeferBuf)));
        }
        lin_fn_DeferResetThread();
    }
}

static void lin_fn_TestFailCstr(char * v_msg) {
    lin_test_fail(lin_fn_RtStrLit(v_msg, ((int64_t)(strlen(v_msg)))));
}

static bool lin_fn_RtStrEq(lin_T_RtString v_a, lin_T_RtString v_b) {
    if (((v_a).f_len != (v_b).f_len)) {
        bool _lin_ret = false;
        return _lin_ret;
    }
    if ((((v_a).f_len == ((int64_t)0)) || (((int64_t)(uintptr_t)((v_a).f_data)) == ((int64_t)(uintptr_t)((v_b).f_data))))) {
        bool _lin_ret = true;
        return _lin_ret;
    }
    bool _lin_b1 = {0};
    {
        if (((v_a).f_len <= ((int64_t)32))) {
            uint8_t * v_pa = ((uint8_t *)((v_a).f_data));
            uint8_t * v_pb = ((uint8_t *)((v_b).f_data));
            int64_t v_i = ((int64_t)0);
            while ((v_i < (v_a).f_len)) {
                if ((((v_pa)[v_i]) != ((v_pb)[v_i]))) {
                    bool _lin_ret = false;
                    return _lin_ret;
                }
                v_i += ((int64_t)1);
            }
            bool _lin_ret = true;
            return _lin_ret;
        }
        _lin_b1 = (memcmp(((void *)((v_a).f_data)), ((void *)((v_b).f_data)), ((size_t)((v_a).f_len))) == ((int)0));
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

static char * lin_fn_GcAllocRawBytes(int64_t v_sz) {
    char * _lin_ret = ((char *)(lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)(v_sz)))));
    return _lin_ret;
}

static lin_T_RtString lin_fn_RtStrHeap(char * v_p, int64_t v_len) {
    lin_T_RtString _lin_ret = ((lin_T_RtString){ .f_data = v_p, .f_len = v_len, .f_heap = ((uint8_t)1) });
    return _lin_ret;
}

static void lin_fn_UnixInitGcMutex(void) {
    {
        pthread_mutex_init(((void *)(((uint64_t *)((lin_g_gUnixGcMutex).data)))), ((void *)NULL));
    }
}

static void lin_fn_UnixWriteFdRaw(int v_fd, char * v_data, int64_t v_len, bool v_nl) {
    {
        fflush(((void *)NULL));
        if (((!(((v_data) == NULL))) && (v_len > ((int64_t)0)))) {
            int64_t v_off = ((int64_t)0);
            while ((v_off < v_len)) {
                int64_t v_n = write(v_fd, ((void *)(((v_data) + (v_off)))), ((size_t)((v_len - v_off))));
                if ((v_n <= ((int64_t)0))) {
                    break;
                }
                v_off += v_n;
            }
        }
        if (v_nl) {
            uint8_t v_nlByte = ((uint8_t)(((int64_t)10)));
            write(v_fd, ((void *)((&(v_nlByte)))), ((size_t)(((int64_t)1))));
        }
    }
}

static bool lin_fn_PlatReadStdinByte(uint8_t * v_outByte) {
    bool _lin_b1 = {0};
    {
        int64_t v_got = read(((int)(((int64_t)0))), ((void *)(v_outByte)), ((size_t)(((int64_t)1))));
        _lin_b1 = (v_got == ((int64_t)1));
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

static int64_t lin_fn_PlatReadStdinExact(uint8_t * v_buf, int64_t v_n) {
    int64_t _lin_b1 = {0};
    {
        int64_t v_off = ((int64_t)0);
        while ((v_off < v_n)) {
            int64_t v_got = read(((int)(((int64_t)0))), ((void *)(((v_buf) + (v_off)))), ((size_t)((v_n - v_off))));
            if ((v_got <= ((int64_t)0))) {
                break;
            }
            v_off += v_got;
        }
        _lin_b1 = v_off;
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

static void lin_fn_PlatInitConsoleUtf8(void) {
}

static void lin_fn_ListPushRtString(lin_T_RtList * v_lPtr, lin_T_RtString v_s) {
    {
        lin_T_RtList v_l = (*(v_lPtr));
        lin_list_ensure(v_lPtr, ((v_l).f_len + ((int64_t)1)));
        v_l = (*(v_lPtr));
        lin_T_RtString * v_slot = ((((lin_T_RtString *)((v_l).f_data))) + ((v_l).f_len));
        (*(v_slot)) = v_s;
        (v_l).f_len += ((int64_t)1);
        (*(v_lPtr)) = v_l;
    }
}

static int64_t lin_fn_UnixDirentNameOff(void) {
    int64_t _lin_ret = ((int64_t)19);
    return _lin_ret;
}

static bool lin_fn_IsDotOrDotDot(char * v_name) {
    bool _lin_b1 = {0};
    {
        uint8_t v_c0 = ((uint8_t)(((v_name)[((int64_t)0)])));
        if ((v_c0 != ((uint8_t)46u))) {
            bool _lin_ret = false;
            return _lin_ret;
        }
        uint8_t v_c1 = ((uint8_t)(((v_name)[((int64_t)1)])));
        if ((v_c1 == ((uint8_t)(((int64_t)0))))) {
            bool _lin_ret = true;
            return _lin_ret;
        }
        _lin_b1 = ((v_c1 == ((uint8_t)46u)) && (((uint8_t)(((v_name)[((int64_t)2)]))) == ((uint8_t)(((int64_t)0)))));
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

static void lin_fn_PlatSortRtStrings(lin_T_RtString * v_arr, int64_t v_count) {
    if ((v_count <= ((int64_t)1))) {
        return;
    }
    {
        int64_t v_gap = ((v_count) / (((int64_t)2)));
        while ((v_gap > ((int64_t)0))) {
            int64_t v_i = v_gap;
            while ((v_i < v_count)) {
                lin_T_RtString v_tmp = (*(((v_arr) + (v_i))));
                int64_t v_j = v_i;
                while (((v_j >= v_gap) && (lin_fn_PlatCmpRtStr((*(((v_arr) + ((v_j - v_gap))))), v_tmp) > ((int)(((int64_t)0)))))) {
                    (*(((v_arr) + (v_j)))) = (*(((v_arr) + ((v_j - v_gap)))));
                    v_j -= v_gap;
                }
                (*(((v_arr) + (v_j)))) = v_tmp;
                v_i += ((int64_t)1);
            }
            v_gap /= ((int64_t)2);
        }
    }
}

static void lin_fn_PlatMkdirSingle(char * v_path) {
    {
        mkdir(v_path, ((uint32_t)(((int64_t)0x1ED))));
    }
}

static void * lin_fn_UnixThreadEntry(void * v_arg) {
    lin_rt_task_run_and_cleanup(v_arg);
    void * _lin_ret = ((void *)NULL);
    return _lin_ret;
}

static void lin_fn_SbGrow(lin_T_RtStringBuilder * v_sbPtr, int64_t v_extra) {
    {
        lin_T_RtStringBuilder v_sb = (*(v_sbPtr));
        if (((((v_sb).f_len + v_extra) + ((int64_t)1)) <= (v_sb).f_cap)) {
            return;
        }
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        int64_t v_ncap = ((v_sb).f_cap * ((int64_t)2));
        while ((v_ncap < (((v_sb).f_len + v_extra) + ((int64_t)1)))) {
            v_ncap *= ((int64_t)2);
        }
        char * v_nbuf = lin_fn_GcAllocRawBytes(v_ncap);
        if (((v_sb).f_len > ((int64_t)0))) {
            memcpy(((void *)(v_nbuf)), ((void *)((v_sb).f_data)), ((size_t)((v_sb).f_len)));
        }
        (v_sb).f_data = v_nbuf;
        (v_sb).f_cap = v_ncap;
        (*(v_sbPtr)) = v_sb;
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
    }
}

static void lin_fn_SbAppendCstrLen(lin_T_RtStringBuilder * v_sbPtr, char * v_p, int64_t v_len) {
    if ((v_len <= ((int64_t)0))) {
        return;
    }
    {
        lin_fn_SbGrow(v_sbPtr, v_len);
        lin_T_RtStringBuilder v_sb = (*(v_sbPtr));
        memcpy(((void *)((((v_sb).f_data) + ((v_sb).f_len)))), ((void *)(v_p)), ((size_t)(v_len)));
        (v_sb).f_len += v_len;
        (*(v_sbPtr)) = v_sb;
    }
}

static void lin_fn_NotifyChanWaiters(lin_T_RtChannel * v_chPtr) {
    {
        lin_T_RtChanWaitNode * v_w = (v_chPtr)->f_waiters;
        while ((!(((v_w) == NULL)))) {
            lin_T_RtSelectSignal * v_sig = (v_w)->f_sig;
            if ((!(((v_sig) == NULL)))) {
                lin_plat_mutex_lock((v_sig)->f_lock);
                (v_sig)->f_notified = true;
                lin_plat_cond_signal((v_sig)->f_cond);
                lin_plat_mutex_unlock((v_sig)->f_lock);
            }
            v_w = (v_w)->f_next;
        }
    }
}

static lin_T_RtSelectSignal * lin_fn_EnsureSelectSignal(void) {
    lin_T_RtSelectSignal * _lin_b1 = {0};
    {
        lin_T_RtSelectSignal * v_sig = (&(lin_g_gSelectSignal));
        if ((!((v_sig)->f_inited))) {
            (v_sig)->f_lock = lin_plat_mutex_create();
            (v_sig)->f_cond = lin_plat_cond_create();
            (v_sig)->f_notified = false;
            (v_sig)->f_inited = true;
        }
        _lin_b1 = v_sig;
    }
    lin_T_RtSelectSignal * _lin_ret = _lin_b1;
    return _lin_ret;
}

static int64_t lin_fn_SelectRunWithBufs(lin_T_RtSelectCase * v_casesPtr, int64_t v_count, bool v_hasDefault, bool * v_outOk, lin_T_RtChannel * * v_uniqChans, lin_T_RtChanWaitNode * v_waitNodes) {
    int64_t _lin_b1 = {0};
    {
        int64_t v_uniqCount = ((int64_t)0);
        int64_t v_ci = ((int64_t)0);
        while ((v_ci < v_count)) {
            lin_T_RtSelectCase v_c = ((v_casesPtr)[v_ci]);
            if ((((v_c).f_kind != ((int)(((int64_t)0)))) && (!((((v_c).f_ch) == NULL))))) {
                bool v_seen = false;
                int64_t v_ui = ((int64_t)0);
                while ((v_ui < v_uniqCount)) {
                    if ((((int64_t)(uintptr_t)(((v_uniqChans)[v_ui]))) == ((int64_t)(uintptr_t)((v_c).f_ch)))) {
                        v_seen = true;
                        break;
                    }
                    v_ui += ((int64_t)1);
                }
                if ((!(v_seen))) {
                    ((v_uniqChans)[v_uniqCount]) = (v_c).f_ch;
                    v_uniqCount += ((int64_t)1);
                }
            }
            v_ci += ((int64_t)1);
        }
        if ((v_uniqCount == ((int64_t)0))) {
            if ((!(((v_outOk) == NULL)))) {
                (*(v_outOk)) = false;
            }
            if (v_hasDefault) {
                int64_t _lin_ret = (-((int64_t)1));
                return _lin_ret;
            }
            lin_T_RtSelectSignal * v_sig = lin_fn_EnsureSelectSignal();
            lin_plat_mutex_lock((v_sig)->f_lock);
            (v_sig)->f_notified = false;
            while ((!((v_sig)->f_notified))) {
                lin_plat_cond_wait((v_sig)->f_cond, (v_sig)->f_lock);
            }
            lin_plat_mutex_unlock((v_sig)->f_lock);
            int64_t _lin_ret = (-((int64_t)1));
            return _lin_ret;
        }
        int64_t v_si = ((int64_t)1);
        while ((v_si < v_uniqCount)) {
            lin_T_RtChannel * v_key = ((v_uniqChans)[v_si]);
            int64_t v_sj = (v_si - ((int64_t)1));
            while (((v_sj >= ((int64_t)0)) && (((int64_t)(uintptr_t)(((v_uniqChans)[v_sj]))) > ((int64_t)(uintptr_t)(v_key))))) {
                ((v_uniqChans)[(v_sj + ((int64_t)1))]) = ((v_uniqChans)[v_sj]);
                v_sj -= ((int64_t)1);
            }
            ((v_uniqChans)[(v_sj + ((int64_t)1))]) = v_key;
            v_si += ((int64_t)1);
        }
        lin_g_gSelectRng = ((lin_g_gSelectRng * ((uint64_t)6364136223846793005ULL)) + ((uint64_t)1442695040888963407ULL));
        int64_t v_startOff = ((((int64_t)(((lin_g_gSelectRng >> ((int64_t)16)) & ((uint64_t)0x7FFFFFFFFFFFFFFFULL))))) % (v_count));
        lin_T_RtSelectSignal * v_sig = lin_fn_EnsureSelectSignal();
        while (true) {
            int64_t v_li = ((int64_t)0);
            while ((v_li < v_uniqCount)) {
                lin_plat_chan_lock((((v_uniqChans)[v_li]))->f_osSync);
                v_li += ((int64_t)1);
            }
            int64_t v_k = ((int64_t)0);
            while ((v_k < v_count)) {
                int64_t v_idx = (((v_startOff + v_k)) % (v_count));
                lin_T_RtSelectCase v_c = ((v_casesPtr)[v_idx]);
                if ((((v_c).f_kind == ((int)(((int64_t)1)))) && (!((((v_c).f_ch) == NULL))))) {
                    lin_T_RtChannel v_ch = (*((v_c).f_ch));
                    if (((v_ch).f_count > ((int64_t)0))) {
                        int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
                        if (((!((((v_c).f_valPtr) == NULL))) && (v_esz > ((int64_t)0)))) {
                            memcpy((v_c).f_valPtr, ((void *)((((v_ch).f_buf) + ((v_esz * (v_ch).f_head))))), (v_ch).f_elemSize);
                        }
                        (v_ch).f_head = ((((v_ch).f_head + ((int64_t)1))) % ((v_ch).f_cap));
                        (v_ch).f_count -= ((int64_t)1);
                        (*((v_c).f_ch)) = v_ch;
                        lin_plat_chan_signal_not_full((v_ch).f_osSync);
                        lin_fn_NotifyChanWaiters((v_c).f_ch);
                        lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
                        if ((!(((v_outOk) == NULL)))) {
                            (*(v_outOk)) = true;
                        }
                        int64_t _lin_ret = v_idx;
                        return _lin_ret;
                    } else {
                        if ((v_ch).f_closed) {
                            if (((!((((v_c).f_valPtr) == NULL))) && (((int64_t)((v_ch).f_elemSize)) > ((int64_t)0)))) {
                                memset((v_c).f_valPtr, ((int)(((int64_t)0))), (v_ch).f_elemSize);
                            }
                            lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
                            if ((!(((v_outOk) == NULL)))) {
                                (*(v_outOk)) = false;
                            }
                            int64_t _lin_ret = v_idx;
                            return _lin_ret;
                        }
                    }
                } else {
                    if ((((v_c).f_kind == ((int)(((int64_t)2)))) && (!((((v_c).f_ch) == NULL))))) {
                        lin_T_RtChannel v_ch = (*((v_c).f_ch));
                        if ((v_ch).f_closed) {
                            lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
                            if ((!(((v_outOk) == NULL)))) {
                                (*(v_outOk)) = false;
                            }
                            int64_t _lin_ret = v_idx;
                            return _lin_ret;
                        } else {
                            if (((v_ch).f_count < (v_ch).f_cap)) {
                                int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
                                int64_t v_tail = ((((v_ch).f_head + (v_ch).f_count)) % ((v_ch).f_cap));
                                if (((!((((v_c).f_valPtr) == NULL))) && (v_esz > ((int64_t)0)))) {
                                    memcpy(((void *)((((v_ch).f_buf) + ((v_esz * v_tail))))), (v_c).f_valPtr, (v_ch).f_elemSize);
                                }
                                (v_ch).f_count += ((int64_t)1);
                                (*((v_c).f_ch)) = v_ch;
                                lin_plat_chan_signal_not_empty((v_ch).f_osSync);
                                lin_fn_NotifyChanWaiters((v_c).f_ch);
                                lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
                                if ((!(((v_outOk) == NULL)))) {
                                    (*(v_outOk)) = true;
                                }
                                int64_t _lin_ret = v_idx;
                                return _lin_ret;
                            }
                        }
                    }
                }
                v_k += ((int64_t)1);
            }
            if (v_hasDefault) {
                lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
                if ((!(((v_outOk) == NULL)))) {
                    (*(v_outOk)) = false;
                }
                int64_t _lin_ret = (-((int64_t)1));
                return _lin_ret;
            }
            lin_plat_mutex_lock((v_sig)->f_lock);
            (v_sig)->f_notified = false;
            lin_plat_mutex_unlock((v_sig)->f_lock);
            int64_t v_wi = ((int64_t)0);
            while ((v_wi < v_uniqCount)) {
                ((v_waitNodes)[v_wi]) = ((lin_T_RtChanWaitNode){ .f_sig = v_sig, .f_next = (((v_uniqChans)[v_wi]))->f_waiters });
                (((v_uniqChans)[v_wi]))->f_waiters = (&(((v_waitNodes)[v_wi])));
                v_wi += ((int64_t)1);
            }
            lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
            lin_plat_mutex_lock((v_sig)->f_lock);
            while ((!((v_sig)->f_notified))) {
                lin_plat_cond_wait((v_sig)->f_cond, (v_sig)->f_lock);
            }
            lin_plat_mutex_unlock((v_sig)->f_lock);
            int64_t v_ri = ((int64_t)0);
            while ((v_ri < v_uniqCount)) {
                lin_plat_chan_lock((((v_uniqChans)[v_ri]))->f_osSync);
                lin_T_RtChanWaitNode * v_prev = ((lin_T_RtChanWaitNode *)NULL);
                lin_T_RtChanWaitNode * v_cur = (((v_uniqChans)[v_ri]))->f_waiters;
                lin_T_RtChanWaitNode * v_target = (&(((v_waitNodes)[v_ri])));
                while ((!(((v_cur) == NULL)))) {
                    if ((((int64_t)(uintptr_t)(v_cur)) == ((int64_t)(uintptr_t)(v_target)))) {
                        if (((v_prev) == NULL)) {
                            (((v_uniqChans)[v_ri]))->f_waiters = (v_cur)->f_next;
                        } else {
                            (v_prev)->f_next = (v_cur)->f_next;
                        }
                        break;
                    }
                    v_prev = v_cur;
                    v_cur = (v_cur)->f_next;
                }
                v_ri += ((int64_t)1);
            }
            lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
        }
        _lin_b1 = (-((int64_t)1));
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

static void lin_fn_DeferResetThread(void) {
    {
        lin_g_gDeferBuf = ((uint8_t *)NULL);
        lin_g_gDeferCap = ((size_t)(((int64_t)0)));
        lin_g_gDeferUsed = ((size_t)(((int64_t)0)));
        lin_g_gDeferTopOff = ((size_t)(((int64_t)0)));
    }
}

static void lin_fn_LinTaskRecoverTramp(void * v_rawTask) {
    {
        lin_T_RtTask v_t = (*(((lin_T_RtTask *)(v_rawTask))));
        ((v_t).f_fn)((v_t).f_env, (v_t).f_res);
    }
}

static void lin_fn_DeferMarkGcEntries(void) {
    {
        if (((lin_g_gDeferBuf) == NULL)) {
            return;
        }
        int64_t v_off = ((int64_t)(lin_g_gDeferTopOff));
        while ((v_off != ((int64_t)0))) {
            lin_T_RtDeferEntry v_de = (*(((lin_T_RtDeferEntry *)(((lin_g_gDeferBuf) + (v_off))))));
            if (((!((((v_de).f_trace) == NULL))) && (((int64_t)((v_de).f_envSize)) > ((int64_t)0)))) {
                ((v_de).f_trace)(((void *)(((((lin_g_gDeferBuf) + (v_off))) + (((int64_t)sizeof(lin_T_RtDeferEntry)))))));
            }
            v_off = ((int64_t)((v_de).f_prevTopOff));
        }
    }
}

static int lin_fn_PlatCmpRtStr(lin_T_RtString v_a, lin_T_RtString v_b) {
    int _lin_b1 = {0};
    {
        int64_t _lin_b2 = {0};
        if (((v_a).f_len < (v_b).f_len)) {
            _lin_b2 = (v_a).f_len;
        } else {
            _lin_b2 = (v_b).f_len;
        }
        int64_t v_minLen = _lin_b2;
        if ((((v_minLen > ((int64_t)0)) && (!((((v_a).f_data) == NULL)))) && (!((((v_b).f_data) == NULL))))) {
            int v_cmp = memcmp(((void *)((v_a).f_data)), ((void *)((v_b).f_data)), ((size_t)(v_minLen)));
            if ((v_cmp != ((int)(((int64_t)0))))) {
                int _lin_ret = v_cmp;
                return _lin_ret;
            }
        }
        if (((v_a).f_len < (v_b).f_len)) {
            int _lin_ret = ((int)((-(((int64_t)1)))));
            return _lin_ret;
        }
        if (((v_a).f_len > (v_b).f_len)) {
            int _lin_ret = ((int)(((int64_t)1)));
            return _lin_ret;
        }
        _lin_b1 = ((int)(((int64_t)0)));
    }
    int _lin_ret = _lin_b1;
    return _lin_ret;
}

static void lin_fn_SelectUnlockAll(lin_T_RtChannel * * v_uniqChans, int64_t v_uniqCount) {
    {
        int64_t v_i = (v_uniqCount - ((int64_t)1));
        while ((v_i >= ((int64_t)0))) {
            lin_plat_chan_unlock((((v_uniqChans)[v_i]))->f_osSync);
            v_i -= ((int64_t)1);
        }
    }
}

#else
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

typedef struct lin_T_RtUnixChanSync lin_T_RtUnixChanSync;
typedef struct lin_T_RtTypeDesc lin_T_RtTypeDesc;
typedef struct lin_T_RtGcRootFrame lin_T_RtGcRootFrame;
typedef struct lin_T_RtGcHeader lin_T_RtGcHeader;
typedef struct lin_T_RtDeferEntry lin_T_RtDeferEntry;
typedef struct lin_T_RtString lin_T_RtString;
typedef struct lin_T_RtStringBuilder lin_T_RtStringBuilder;
typedef struct lin_T_RtList lin_T_RtList;
typedef struct lin_T_RtSlice lin_T_RtSlice;
typedef struct lin_T_RtMap lin_T_RtMap;
typedef struct lin_T_RtMutex lin_T_RtMutex;
typedef struct lin_T_RtSelectSignal lin_T_RtSelectSignal;
typedef struct lin_T_RtChanWaitNode lin_T_RtChanWaitNode;
typedef struct lin_T_RtSelectCase lin_T_RtSelectCase;
typedef struct lin_T_RtChannel lin_T_RtChannel;
typedef struct lin_T_RtTask lin_T_RtTask;
typedef struct lin_E_AttrTarget lin_E_AttrTarget;
typedef struct lin_E_TargetOS lin_E_TargetOS;
typedef struct lin_E_TargetArch lin_E_TargetArch;
typedef struct lin_E_BuildMode lin_E_BuildMode;
typedef struct lin_E_Ordering lin_E_Ordering;
typedef struct lin_E_ChanSendError lin_E_ChanSendError;
typedef struct lin_E_TrySend lin_E_TrySend;
typedef void (*lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)(void *);
typedef uint64_t (*lin_CF_CFunc_Fn_RawPtr__CVoid__U64)(void *);
typedef bool (*lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool)(void *, void *);
typedef void (*lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Unit)(void *, void *);
typedef void (*lin_CF_CFunc_Fn__Unit)(void);
typedef void * (*lin_CF_CFunc_Fn_RawPtr__CVoid__RawPtr__CVoid)(void *);

typedef struct { uint64_t data[8]; } lin_Arr_U64_8;
typedef struct { uint8_t data[4096]; } lin_Arr_U8_4096;
typedef struct { uint64_t data[4]; } lin_Arr_U64_4;
typedef struct { char data[128]; } lin_Arr_CChar_128;
typedef struct { char data[512]; } lin_Arr_CChar_512;
typedef struct { int64_t data[2]; } lin_Arr_I64_2;
typedef struct { char data[32]; } lin_Arr_CChar_32;
typedef struct { char data[64]; } lin_Arr_CChar_64;
typedef struct { char data[4]; } lin_Arr_CChar_4;
typedef struct { lin_T_RtChannel * data[64]; } lin_Arr_RawPtr__RtChannel_64;
struct lin_T_RtUnixChanSync {
    lin_Arr_U64_8 f_mu;
    lin_Arr_U64_8 f_notEmpty;
    lin_Arr_U64_8 f_notFull;
};
struct lin_T_RtTypeDesc {
    char * f_name;
    size_t f_size;
    size_t f_ptrCount;
    size_t * f_ptrOffsets;
    lin_CF_CFunc_Fn_RawPtr__CVoid__Unit f_trace;
};
struct lin_T_RtGcRootFrame {
    lin_T_RtGcRootFrame * f_prev;
    size_t f_count;
    void * * * f_slots;
    void * f_tracedAddr;
    lin_CF_CFunc_Fn_RawPtr__CVoid__Unit f_tracedFn;
};
struct lin_T_RtGcHeader {
    lin_T_RtGcHeader * f_next;
    lin_T_RtTypeDesc * f_desc;
    uint8_t f_marked;
};
struct lin_T_RtDeferEntry {
    lin_CF_CFunc_Fn_RawPtr__CVoid__Unit f_fn;
    lin_CF_CFunc_Fn_RawPtr__CVoid__Unit f_trace;
    size_t f_prevTopOff;
    size_t f_prevUsed;
    size_t f_envSize;
    size_t f_pad;
};
struct lin_T_RtString {
    char * f_data;
    int64_t f_len;
    uint8_t f_heap;
};
struct lin_T_RtStringBuilder {
    char * f_data;
    int64_t f_len;
    int64_t f_cap;
};
struct lin_T_RtList {
    void * f_data;
    int64_t f_len;
    int64_t f_cap;
    size_t f_elemSize;
    int f_elemKind;
    lin_T_RtTypeDesc * f_elemDesc;
};
struct lin_T_RtSlice {
    void * f_data;
    int64_t f_len;
};
struct lin_T_RtMap {
    uint8_t * f_states;
    uint8_t * f_keys;
    uint8_t * f_vals;
    int64_t f_len;
    int64_t f_cap;
    size_t f_keySize;
    size_t f_valSize;
    lin_CF_CFunc_Fn_RawPtr__CVoid__U64 f_hash;
    lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool f_eq;
    int f_keyKind;
    lin_T_RtTypeDesc * f_keyDesc;
    int f_valKind;
    lin_T_RtTypeDesc * f_valDesc;
};
struct lin_T_RtMutex {
    void * f_val;
    size_t f_valSize;
    int f_valKind;
    lin_T_RtTypeDesc * f_valDesc;
    void * f_osLock;
};
struct lin_T_RtSelectSignal {
    void * f_lock;
    void * f_cond;
    bool f_notified;
    bool f_inited;
};
struct lin_T_RtChanWaitNode {
    lin_T_RtSelectSignal * f_sig;
    lin_T_RtChanWaitNode * f_next;
};
struct lin_T_RtSelectCase {
    lin_T_RtChannel * f_ch;
    int f_kind;
    void * f_valPtr;
};
struct lin_T_RtChannel {
    uint8_t * f_buf;
    int64_t f_cap;
    int64_t f_head;
    int64_t f_count;
    size_t f_elemSize;
    int f_elemKind;
    lin_T_RtTypeDesc * f_elemDesc;
    bool f_closed;
    void * f_osSync;
    lin_T_RtChanWaitNode * f_waiters;
};
struct lin_T_RtTask {
    lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Unit f_fn;
    void * f_env;
    void * f_res;
    size_t f_resSize;
    int f_resKind;
    lin_T_RtTypeDesc * f_resDesc;
    bool f_panicked;
    lin_T_RtString f_panicMsg;
    bool f_joined;
    void * f_osThread;
};
struct lin_E_AttrTarget {
    int32_t tag;
};
struct lin_E_TargetOS {
    int32_t tag;
};
struct lin_E_TargetArch {
    int32_t tag;
};
struct lin_E_BuildMode {
    int32_t tag;
};
struct lin_E_Ordering {
    int32_t tag;
};
struct lin_E_ChanSendError {
    int32_t tag;
};
struct lin_E_TrySend {
    int32_t tag;
};

typedef struct { lin_T_RtChanWaitNode data[64]; } lin_Arr_RtChanWaitNode_64;
lin_T_RtList * lin_list_new_traced(size_t v_elemSizeIn, int64_t v_initCapIn, int v_kind, lin_T_RtTypeDesc * v_elemDesc);
lin_T_RtList * lin_list_new(size_t v_elemSize, int64_t v_initCap);
void lin_list_ensure(lin_T_RtList * v_lPtr, int64_t v_need);
void lin_list_check_bounds(int64_t v_idx, int64_t v_len);
lin_T_RtSlice lin_list_slice(lin_T_RtList * v_lPtr, int64_t v_startIn, int64_t v_endIn);
lin_T_RtSlice lin_slice_sub(lin_T_RtSlice v_s, int64_t v_startIn, int64_t v_endIn, size_t v_elemSize);
uint64_t lin_hash_i64(void * v_key);
bool lin_eq_i64_ptr(void * v_a, void * v_b);
uint64_t lin_hash_str(void * v_key);
bool lin_eq_str_ptr(void * v_a, void * v_b);
static void lin_fn_MapAllocBuckets(lin_T_RtMap * v_mPtr, int64_t v_cap);
lin_T_RtMap * lin_map_new_traced2(size_t v_keySizeIn, size_t v_valSize, lin_CF_CFunc_Fn_RawPtr__CVoid__U64 v_hashFn, lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool v_eqFn, int v_keyKind, lin_T_RtTypeDesc * v_keyDesc, int v_valKind, lin_T_RtTypeDesc * v_valDesc);
lin_T_RtMap * lin_map_new_traced(size_t v_keySizeIn, size_t v_valSize, lin_CF_CFunc_Fn_RawPtr__CVoid__U64 v_hashFn, lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool v_eqFn, int v_keyKind, int v_valKind, lin_T_RtTypeDesc * v_valDesc);
lin_T_RtMap * lin_map_new(size_t v_keySize, size_t v_valSize, lin_CF_CFunc_Fn_RawPtr__CVoid__U64 v_hashFn, lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool v_eqFn);
static void lin_fn_MapRehash(lin_T_RtMap * v_mPtr, int64_t v_newCap);
void lin_map_set(lin_T_RtMap * v_mPtr, void * v_key, void * v_val);
static int64_t lin_fn_MapFind(lin_T_RtMap * v_mPtr, void * v_key);
bool lin_map_get(lin_T_RtMap * v_mPtr, void * v_key, void * v_outVal);
bool lin_map_has(lin_T_RtMap * v_mPtr, void * v_key);
bool lin_map_delete(lin_T_RtMap * v_mPtr, void * v_key);
int64_t lin_map_len(lin_T_RtMap * v_mPtr);
int64_t lin_map_cap(lin_T_RtMap * v_mPtr);
bool lin_map_entry_at(lin_T_RtMap * v_mPtr, int64_t v_idx, void * v_outKey, void * v_outVal);
size_t lin_defer_mark(void);
void lin_defer_push(lin_CF_CFunc_Fn_RawPtr__CVoid__Unit v_fn, lin_CF_CFunc_Fn_RawPtr__CVoid__Unit v_trace, void * v_env, size_t v_envSize);
void lin_defer_run_until(size_t v_mark);
static void lin_fn_DeferMarkGcEntries(void);
size_t lin_rt_defer_used(void);
void lin_rt_defer_restore(size_t v_topOff, size_t v_used);
static void lin_fn_DeferResetThread(void);
static void lin_fn_DeferCleanupThread(void);
static void lin_fn_TraceStringBuilder(void * v_raw);
static void lin_fn_TraceList(void * v_raw);
static void lin_fn_TraceMap(void * v_raw);
static void lin_fn_TraceChannel(void * v_raw);
static void lin_fn_TraceMutex(void * v_raw);
static void lin_fn_TraceTask(void * v_raw);
static void lin_fn_GcMarkElem(uint8_t * v_elem, int v_kind, lin_T_RtTypeDesc * v_desc);
static void lin_fn_GcMarkPtr(void * v_payload);
void lin_gc_mark(void * v_payload);
void lin_gc_mark_str(lin_T_RtString v_s);
void lin_gc_trace_str(void * v_raw);
static void lin_fn_GcCollectLocked(void);
void lin_gc_collect(void);
static void * lin_fn_GcAllocRaw(lin_T_RtTypeDesc * v_desc, size_t v_payloadSize);
void * lin_gc_alloc(lin_T_RtTypeDesc * v_desc);
void lin_gc_shutdown(void);
size_t lin_gc_live_objects(void);
int lin_rt_gc_inhibit_get(void);
void lin_rt_gc_inhibit_set(int v_v);
void * lin_rt_gc_alloc_bytes(size_t v_sz);
_Noreturn void lin_os_exit(int64_t v_code);
_Noreturn void lin_panic(lin_T_RtString v_msg);
static void lin_fn_TestFailCstr(char * v_msg);
void lin_assert(bool v_cond, lin_T_RtString v_msg);
void lin_assert_eq_i64(int64_t v_actual, int64_t v_expected);
void lin_assert_eq_f64(double v_actual, double v_expected);
void lin_assert_eq_bool(bool v_actual, bool v_expected);
void lin_assert_eq_str(lin_T_RtString v_actual, lin_T_RtString v_expected);
void lin_assert_ne_i64(int64_t v_actual, int64_t v_expected);
void lin_assert_ne_f64(double v_actual, double v_expected);
void lin_assert_ne_bool(bool v_actual, bool v_expected);
void lin_assert_ne_str(lin_T_RtString v_actual, lin_T_RtString v_expected);
lin_T_RtString lin_test_temp_dir(lin_T_RtString v_testName);
void lin_bench_keep(void * v_p);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int64_t write(int, void *, size_t);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int64_t read(int, void *, size_t);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int clock_gettime(int, int64_t *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int mkdir(char *, uint32_t);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern void * opendir(char *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern void * readdir(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int closedir(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_mutex_init(void *, void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_mutex_lock(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_mutex_unlock(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_cond_init(void *, void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_cond_wait(void *, void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_cond_signal(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_cond_broadcast(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_once(void *, lin_CF_CFunc_Fn__Unit);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_create(void * *, void *, lin_CF_CFunc_Fn_RawPtr__CVoid__RawPtr__CVoid, void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern int pthread_join(void *, void * *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
static void lin_fn_UnixInitGcMutex(void);
void lin_plat_gc_lock(void);
void lin_plat_gc_unlock(void);
static void lin_fn_UnixWriteFdRaw(int v_fd, char * v_data, int64_t v_len, bool v_nl);
void lin_plat_write_stdout(char * v_data, int64_t v_len, bool v_nl);
void lin_plat_write_stderr(char * v_data, int64_t v_len, bool v_nl);
void lin_plat_write_panic(char * v_data, int64_t v_len);
void lin_plat_flush_stdout(void);
void lin_os_write_stdout(lin_T_RtString v_s);
static bool lin_fn_PlatReadStdinByte(uint8_t * v_outByte);
lin_T_RtString lin_os_read_stdin_line(void);
static int64_t lin_fn_PlatReadStdinExact(uint8_t * v_buf, int64_t v_n);
lin_T_RtString lin_os_read_stdin_bytes(int64_t v_n);
static void lin_fn_PlatInitConsoleUtf8(void);
void lin_set_args(int v_argc, char * * v_argv);
static void lin_fn_ListPushRtString(lin_T_RtList * v_lPtr, lin_T_RtString v_s);
lin_T_RtList * lin_os_args(void);
lin_T_RtString lin_os_env(lin_T_RtString v_name);
lin_T_RtString lin_os_read_file(lin_T_RtString v_path);
bool lin_os_write_file(lin_T_RtString v_path, lin_T_RtString v_content);
void * lin_fs_open(lin_T_RtString v_path, lin_T_RtString v_mode);
int64_t lin_fs_write(void * v_fp, lin_T_RtString v_content);
lin_T_RtString lin_fs_read_chunk(void * v_fp, int64_t v_cap);
void lin_fs_close(void * v_fp);
bool lin_os_is_dir(lin_T_RtString v_path);
static bool lin_fn_IsDotOrDotDot(char * v_name);
static int lin_fn_PlatCmpRtStr(lin_T_RtString v_a, lin_T_RtString v_b);
static void lin_fn_PlatSortRtStrings(lin_T_RtString * v_arr, int64_t v_count);
static int64_t lin_fn_UnixDirentNameOff(void);
lin_T_RtList * lin_os_list_dir(lin_T_RtString v_dir);
static void lin_fn_PlatMkdirSingle(char * v_path);
bool lin_os_mkdir_all(lin_T_RtString v_dir);
bool lin_os_remove(lin_T_RtString v_path);
int64_t lin_os_now_nanos(void);
int64_t lin_os_run_cmd(lin_T_RtString v_cmd);
lin_T_RtString lin_os_host_os(void);
lin_T_RtString lin_os_host_arch(void);
void lin_bench_run(char * v_name, lin_CF_CFunc_Fn__Unit v_fn);
void lin_bench_iter(lin_T_RtString v_name, int64_t v_bytesPerOp, lin_CF_CFunc_Fn_RawPtr__CVoid__Unit v_fn, void * v_env);
void * lin_plat_mutex_create(void);
void lin_plat_mutex_lock(void * v_m);
void lin_plat_mutex_unlock(void * v_m);
void * lin_plat_chan_create(void);
void lin_plat_chan_lock(void * v_s);
void lin_plat_chan_unlock(void * v_s);
void lin_plat_chan_wait_not_empty(void * v_s);
void lin_plat_chan_wait_not_full(void * v_s);
void lin_plat_chan_signal_not_empty(void * v_s);
void lin_plat_chan_signal_not_full(void * v_s);
void lin_plat_chan_broadcast_all(void * v_s);
void * lin_plat_cond_create(void);
void lin_plat_cond_wait(void * v_c, void * v_lock);
void lin_plat_cond_signal(void * v_c);
static void * lin_fn_UnixThreadEntry(void * v_arg);
void * lin_plat_thread_spawn(void * v_taskPtr);
void lin_plat_thread_join(void * v_handle);
static char * lin_fn_GcAllocRawBytes(int64_t v_sz);
lin_T_RtString lin_str_concat(lin_T_RtString v_a, lin_T_RtString v_b);
uint8_t lin_str_byte_at(lin_T_RtString v_s, int64_t v_idx);
lin_T_RtString lin_str_slice(lin_T_RtString v_s, int64_t v_startIn, int64_t v_endIn);
bool lin_str_contains(lin_T_RtString v_s, lin_T_RtString v_sub);
lin_T_RtString lin_i64_to_str(int64_t v_n);
void * lin_raw_alloc(int64_t v_bytes);
void lin_raw_free(void * v_ptr);
uint8_t * lin_str_as_raw_ptr(lin_T_RtString v_s);
uint8_t * lin_str_to_cstr(lin_T_RtString v_s);
lin_T_RtString lin_str_from_cstr(uint8_t * v_p);
lin_T_RtString lin_str_from_bytes(uint8_t * v_p, int64_t v_len);
lin_T_RtStringBuilder * lin_sb_new(void);
static void lin_fn_SbGrow(lin_T_RtStringBuilder * v_sbPtr, int64_t v_extra);
void lin_sb_append(lin_T_RtStringBuilder * v_sbPtr, lin_T_RtString v_s);
static void lin_fn_SbAppendCstrLen(lin_T_RtStringBuilder * v_sbPtr, char * v_p, int64_t v_len);
void lin_sb_append_i64(lin_T_RtStringBuilder * v_sbPtr, int64_t v_n);
void lin_sb_append_u64(lin_T_RtStringBuilder * v_sbPtr, uint64_t v_n);
void lin_sb_append_f64(lin_T_RtStringBuilder * v_sbPtr, double v_v);
void lin_sb_append_bool(lin_T_RtStringBuilder * v_sbPtr, bool v_b);
void lin_sb_append_char(lin_T_RtStringBuilder * v_sbPtr, uint32_t v_c);
void lin_sb_append_rune(lin_T_RtStringBuilder * v_sbPtr, uint32_t v_cp);
int64_t lin_sb_len(lin_T_RtStringBuilder * v_sbPtr);
lin_T_RtString lin_sb_build(lin_T_RtStringBuilder * v_sbPtr);
void lin_print_i64(int64_t v_v, bool v_nl);
void lin_print_u64(uint64_t v_v, bool v_nl);
void lin_print_f64(double v_v, bool v_nl);
void lin_print_bool(bool v_v, bool v_nl);
void lin_print_char(uint32_t v_v, bool v_nl);
void lin_print_str(lin_T_RtString v_s, bool v_nl);
lin_T_RtMutex * lin_mutex_new_traced(size_t v_valSizeIn, void * v_initVal, int v_valKind, lin_T_RtTypeDesc * v_valDesc);
lin_T_RtMutex * lin_mutex_new(void);
void * lin_mutex_val_ptr(lin_T_RtMutex * v_mPtr);
void lin_mutex_lock(lin_T_RtMutex * v_mPtr);
void lin_mutex_unlock(lin_T_RtMutex * v_mPtr);
lin_T_RtChannel * lin_chan_new_traced(size_t v_elemSizeIn, int64_t v_capIn, int v_elemKind, lin_T_RtTypeDesc * v_elemDesc);
static void lin_fn_NotifyChanWaiters(lin_T_RtChannel * v_chPtr);
bool lin_chan_send_res(lin_T_RtChannel * v_chPtr, void * v_val);
int lin_chan_try_send(lin_T_RtChannel * v_chPtr, void * v_val);
bool lin_chan_recv(lin_T_RtChannel * v_chPtr, void * v_outVal);
int lin_chan_try_recv(lin_T_RtChannel * v_chPtr, void * v_outVal);
void lin_chan_close(lin_T_RtChannel * v_chPtr);
int64_t lin_chan_len(lin_T_RtChannel * v_chPtr);
int64_t lin_chan_cap(lin_T_RtChannel * v_chPtr);
bool lin_chan_is_closed(lin_T_RtChannel * v_chPtr);
static lin_T_RtSelectSignal * lin_fn_EnsureSelectSignal(void);
static void lin_fn_SelectUnlockAll(lin_T_RtChannel * * v_uniqChans, int64_t v_uniqCount);
static int64_t lin_fn_SelectRunWithBufs(lin_T_RtSelectCase * v_casesPtr, int64_t v_count, bool v_hasDefault, bool * v_outOk, lin_T_RtChannel * * v_uniqChans, lin_T_RtChanWaitNode * v_waitNodes);
int64_t lin_chan_select(lin_T_RtSelectCase * v_casesPtr, int64_t v_count, bool v_hasDefault, bool * v_outOk);
static void lin_fn_LinTaskRecoverTramp(void * v_rawTask);
void lin_rt_task_run_and_cleanup(void * v_rawTask);
lin_T_RtTask * lin_task_spawn_traced(lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Unit v_fn, void * v_env, size_t v_resSizeIn, int v_resKind, lin_T_RtTypeDesc * v_resDesc);
void lin_task_join_val(lin_T_RtTask * v_tPtr, void * v_outRes);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern void * lin_plat_try_recover_unwind(char *, int64_t, lin_T_RtGcRootFrame * *, size_t *, size_t *, int *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern _Noreturn void lin_plat_recover_longjmp(void *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern bool lin_recover_run(lin_CF_CFunc_Fn_RawPtr__CVoid__Unit, void *, lin_T_RtString *);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern bool lin_plat_test_active(void);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wbuiltin-declaration-mismatch"
#endif
extern _Noreturn void lin_test_fail(lin_T_RtString);
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC diagnostic pop
#endif
static lin_T_RtString lin_fn_RtStrLit(char * v_p, int64_t v_len);
static lin_T_RtString lin_fn_RtStrHeap(char * v_p, int64_t v_len);
static bool lin_fn_RtStrEq(lin_T_RtString v_a, lin_T_RtString v_b);
static const int lin_c_ELEM_RAW = ((int)0);
static const int lin_c_ELEM_PTR = ((int)1);
static const int lin_c_ELEM_STR = ((int)2);
static const int lin_c_ELEM_STRUCT = ((int)3);
static _Thread_local lin_Arr_U8_4096 lin_g_gDeferInline = ((lin_Arr_U8_4096){0});
static _Thread_local uint8_t * lin_g_gDeferBuf = ((uint8_t *)NULL);
static _Thread_local size_t lin_g_gDeferCap = ((uint64_t)0ULL);
static _Thread_local size_t lin_g_gDeferUsed = ((uint64_t)0ULL);
static _Thread_local size_t lin_g_gDeferTopOff = ((uint64_t)0ULL);
_Thread_local lin_T_RtGcRootFrame * lin_gc_top_frame = ((lin_T_RtGcRootFrame *)NULL);
static _Thread_local int lin_g_gGcInhibit = ((int)0);
static lin_T_RtGcHeader * lin_g_gGcHead = ((lin_T_RtGcHeader *)NULL);
static size_t lin_g_gGcLiveBytes = ((uint64_t)0ULL);
static size_t lin_g_gGcLiveCount = ((uint64_t)0ULL);
static size_t lin_g_gGcThreshold = (((int64_t)512) * ((int64_t)1024));
static int lin_g_gActiveThreads = ((int)0);
static lin_T_RtTypeDesc lin_g_gRawBytesDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"Bytes"), .f_size = ((size_t)(((int64_t)0))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)NULL) });
static lin_T_RtTypeDesc lin_g_gSbDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"StringBuilder"), .f_size = ((size_t)(((int64_t)sizeof(lin_T_RtStringBuilder)))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_TraceStringBuilder) });
static lin_T_RtTypeDesc lin_g_gListDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"List"), .f_size = ((size_t)(((int64_t)sizeof(lin_T_RtList)))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_TraceList) });
static lin_T_RtTypeDesc lin_g_gMapDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"Map"), .f_size = ((size_t)(((int64_t)sizeof(lin_T_RtMap)))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_TraceMap) });
static lin_T_RtTypeDesc lin_g_gChanDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"Channel"), .f_size = ((size_t)(((int64_t)sizeof(lin_T_RtChannel)))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_TraceChannel) });
static lin_T_RtTypeDesc lin_g_gMutexDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"Mutex"), .f_size = ((size_t)(((int64_t)sizeof(lin_T_RtMutex)))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_TraceMutex) });
static lin_T_RtTypeDesc lin_g_gTaskDesc = ((lin_T_RtTypeDesc){ .f_name = ((char *)"Task"), .f_size = ((size_t)(((int64_t)sizeof(lin_T_RtTask)))), .f_ptrCount = ((size_t)(((int64_t)0))), .f_ptrOffsets = ((size_t *)NULL), .f_trace = ((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_TraceTask) });
static int64_t lin_g_gTestTmpSeq = ((int64_t)0);
static void * lin_g_gBenchSink = ((void *)NULL);
static int lin_g_gArgc = ((int)(((int64_t)0)));
static char * * lin_g_gArgv = ((char * *)NULL);
static lin_Arr_U64_4 lin_g_gUnixGcOnce = ((lin_Arr_U64_4){0});
static lin_Arr_U64_8 lin_g_gUnixGcMutex = ((lin_Arr_U64_8){0});
static _Thread_local lin_T_RtSelectSignal lin_g_gSelectSignal = ((lin_T_RtSelectSignal){ .f_lock = ((void *)NULL), .f_cond = ((void *)NULL), .f_notified = false, .f_inited = false });
static _Thread_local uint64_t lin_g_gSelectRng = ((uint64_t)0x9E3779B97F4A7C15ULL);


static void lin_fn_TraceStringBuilder(void * v_raw) {
    {
        lin_T_RtStringBuilder v_sb = (*(((lin_T_RtStringBuilder *)(v_raw))));
        lin_fn_GcMarkPtr(((void *)((v_sb).f_data)));
    }
}

static void lin_fn_TraceList(void * v_raw) {
    {
        lin_T_RtList v_l = (*(((lin_T_RtList *)(v_raw))));
        lin_fn_GcMarkPtr((v_l).f_data);
        if (((!((((v_l).f_data) == NULL))) && ((v_l).f_elemKind != lin_c_ELEM_RAW))) {
            uint8_t * v_arr = ((uint8_t *)((v_l).f_data));
            int64_t v_esz = ((int64_t)((v_l).f_elemSize));
            int64_t v_i = ((int64_t)0);
            while ((v_i < (v_l).f_len)) {
                lin_fn_GcMarkElem(((v_arr) + ((v_esz * v_i))), (v_l).f_elemKind, (v_l).f_elemDesc);
                v_i += ((int64_t)1);
            }
        }
    }
}

static void lin_fn_TraceMap(void * v_raw) {
    {
        lin_T_RtMap v_m = (*(((lin_T_RtMap *)(v_raw))));
        lin_fn_GcMarkPtr(((void *)((v_m).f_states)));
        lin_fn_GcMarkPtr(((void *)((v_m).f_keys)));
        lin_fn_GcMarkPtr(((void *)((v_m).f_vals)));
        if (((!((((v_m).f_states) == NULL))) && (((v_m).f_keyKind != lin_c_ELEM_RAW) || ((v_m).f_valKind != lin_c_ELEM_RAW)))) {
            int64_t v_ksz = ((int64_t)((v_m).f_keySize));
            int64_t v_vsz = ((int64_t)((v_m).f_valSize));
            int64_t v_i = ((int64_t)0);
            while ((v_i < (v_m).f_cap)) {
                if (((((v_m).f_states)[v_i]) == ((uint8_t)(((int64_t)1))))) {
                    if (((!((((v_m).f_keys) == NULL))) && ((v_m).f_keyKind != lin_c_ELEM_RAW))) {
                        lin_fn_GcMarkElem((((v_m).f_keys) + ((v_ksz * v_i))), (v_m).f_keyKind, (v_m).f_keyDesc);
                    }
                    if (((!((((v_m).f_vals) == NULL))) && ((v_m).f_valKind != lin_c_ELEM_RAW))) {
                        lin_fn_GcMarkElem((((v_m).f_vals) + ((v_vsz * v_i))), (v_m).f_valKind, (v_m).f_valDesc);
                    }
                }
                v_i += ((int64_t)1);
            }
        }
    }
}

static void lin_fn_TraceChannel(void * v_raw) {
    {
        lin_T_RtChannel v_ch = (*(((lin_T_RtChannel *)(v_raw))));
        lin_fn_GcMarkPtr(((void *)((v_ch).f_buf)));
        if (((!((((v_ch).f_buf) == NULL))) && ((v_ch).f_elemKind != lin_c_ELEM_RAW))) {
            int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
            int64_t v_i = ((int64_t)0);
            while ((v_i < (v_ch).f_count)) {
                int64_t v_idx = ((((v_ch).f_head + v_i)) % ((v_ch).f_cap));
                lin_fn_GcMarkElem((((v_ch).f_buf) + ((v_esz * v_idx))), (v_ch).f_elemKind, (v_ch).f_elemDesc);
                v_i += ((int64_t)1);
            }
        }
    }
}

static void lin_fn_TraceMutex(void * v_raw) {
    {
        lin_T_RtMutex v_m = (*(((lin_T_RtMutex *)(v_raw))));
        lin_fn_GcMarkPtr((v_m).f_val);
        if (((!((((v_m).f_val) == NULL))) && ((v_m).f_valKind != lin_c_ELEM_RAW))) {
            lin_fn_GcMarkElem(((uint8_t *)((v_m).f_val)), (v_m).f_valKind, (v_m).f_valDesc);
        }
    }
}

static void lin_fn_TraceTask(void * v_raw) {
    {
        lin_T_RtTask v_t = (*(((lin_T_RtTask *)(v_raw))));
        lin_fn_GcMarkPtr((v_t).f_env);
        lin_fn_GcMarkPtr((v_t).f_res);
        if (((!((((v_t).f_res) == NULL))) && ((v_t).f_resKind != lin_c_ELEM_RAW))) {
            lin_fn_GcMarkElem(((uint8_t *)((v_t).f_res)), (v_t).f_resKind, (v_t).f_resDesc);
        }
        if ((v_t).f_panicked) {
            lin_gc_mark_str((v_t).f_panicMsg);
        }
    }
}

lin_T_RtList * lin_list_new_traced(size_t v_elemSizeIn, int64_t v_initCapIn, int v_kind, lin_T_RtTypeDesc * v_elemDesc) {
    lin_T_RtList * _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtList * v_lPtr = ((lin_T_RtList *)(lin_fn_GcAllocRaw((&(lin_g_gListDesc)), ((size_t)(((int64_t)sizeof(lin_T_RtList)))))));
        size_t _lin_b2 = {0};
        if ((((int64_t)(v_elemSizeIn)) > ((int64_t)0))) {
            _lin_b2 = v_elemSizeIn;
        } else {
            _lin_b2 = ((size_t)(((int64_t)1)));
        }
        size_t v_esz = _lin_b2;
        int64_t _lin_b3 = {0};
        if ((v_initCapIn > ((int64_t)0))) {
            _lin_b3 = v_initCapIn;
        } else {
            _lin_b3 = ((int64_t)4);
        }
        int64_t v_cap = _lin_b3;
        void * v_data = lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)((((int64_t)(v_esz)) * v_cap))));
        (*(v_lPtr)) = ((lin_T_RtList){ .f_data = v_data, .f_len = ((int64_t)0), .f_cap = v_cap, .f_elemSize = v_esz, .f_elemKind = v_kind, .f_elemDesc = v_elemDesc });
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = v_lPtr;
    }
    lin_T_RtList * _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtList * lin_list_new(size_t v_elemSize, int64_t v_initCap) {
    lin_T_RtList * _lin_ret = lin_list_new_traced(v_elemSize, v_initCap, lin_c_ELEM_RAW, ((lin_T_RtTypeDesc *)NULL));
    return _lin_ret;
}

void lin_list_ensure(lin_T_RtList * v_lPtr, int64_t v_need) {
    {
        lin_T_RtList v_l = (*(v_lPtr));
        if ((v_need <= (v_l).f_cap)) {
            return;
        }
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        int64_t _lin_b1 = {0};
        if (((v_l).f_cap > ((int64_t)0))) {
            _lin_b1 = ((v_l).f_cap * ((int64_t)2));
        } else {
            _lin_b1 = ((int64_t)4);
        }
        int64_t v_ncap = _lin_b1;
        while ((v_ncap < v_need)) {
            v_ncap *= ((int64_t)2);
        }
        int64_t v_esz = ((int64_t)((v_l).f_elemSize));
        void * v_ndata = lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)((v_esz * v_ncap))));
        if ((((v_l).f_len > ((int64_t)0)) && (!((((v_l).f_data) == NULL))))) {
            memcpy(v_ndata, (v_l).f_data, ((size_t)((v_esz * (v_l).f_len))));
        }
        (v_l).f_data = v_ndata;
        (v_l).f_cap = v_ncap;
        (*(v_lPtr)) = v_l;
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
    }
}

void lin_list_check_bounds(int64_t v_idx, int64_t v_len) {
    if (((v_idx < ((int64_t)0)) || (v_idx >= v_len))) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            int64_t v_n = ((int64_t)(snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"index %lld out of bounds (len %lld)"), ((long long)(v_idx)), ((long long)(v_len)))));
            lin_panic(lin_fn_RtStrLit(v_p, v_n));
        }
    }
}

lin_T_RtSlice lin_list_slice(lin_T_RtList * v_lPtr, int64_t v_startIn, int64_t v_endIn) {
    lin_T_RtSlice _lin_b1 = {0};
    {
        lin_T_RtList v_l = (*(v_lPtr));
        int64_t v_start = v_startIn;
        int64_t v_end = v_endIn;
        if ((v_start < ((int64_t)0))) {
            v_start = ((int64_t)0);
        }
        if ((v_end > (v_l).f_len)) {
            v_end = (v_l).f_len;
        }
        if ((v_start > v_end)) {
            v_start = v_end;
        }
        int64_t v_esz = ((int64_t)((v_l).f_elemSize));
        void * v_ptr = ((void *)(((((uint8_t *)((v_l).f_data))) + ((v_esz * v_start)))));
        _lin_b1 = ((lin_T_RtSlice){ .f_data = v_ptr, .f_len = (v_end - v_start) });
    }
    lin_T_RtSlice _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtSlice lin_slice_sub(lin_T_RtSlice v_s, int64_t v_startIn, int64_t v_endIn, size_t v_elemSize) {
    int64_t v_start = v_startIn;
    int64_t v_end = v_endIn;
    if ((v_start < ((int64_t)0))) {
        v_start = ((int64_t)0);
    }
    if ((v_end > (v_s).f_len)) {
        v_end = (v_s).f_len;
    }
    if ((v_start > v_end)) {
        v_start = v_end;
    }
    lin_T_RtSlice _lin_b1 = {0};
    {
        void * v_ptr = ((void *)(((((uint8_t *)((v_s).f_data))) + ((((int64_t)(v_elemSize)) * v_start)))));
        _lin_b1 = ((lin_T_RtSlice){ .f_data = v_ptr, .f_len = (v_end - v_start) });
    }
    lin_T_RtSlice _lin_ret = _lin_b1;
    return _lin_ret;
}

uint64_t lin_hash_i64(void * v_key) {
    uint64_t _lin_b1 = {0};
    {
        uint64_t v_x = ((uint64_t)0ULL);
        memcpy(((void *)((&(v_x)))), v_key, ((size_t)(((int64_t)sizeof(int64_t)))));
        v_x = (v_x ^ (v_x >> ((int64_t)33)));
        v_x = (v_x * ((uint64_t)0xff51afd7ed558ccdULL));
        v_x = (v_x ^ (v_x >> ((int64_t)33)));
        _lin_b1 = v_x;
    }
    uint64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_eq_i64_ptr(void * v_a, void * v_b) {
    bool _lin_b1 = {0};
    {
        int64_t v_x = ((int64_t)0);
        int64_t v_y = ((int64_t)0);
        memcpy(((void *)((&(v_x)))), v_a, ((size_t)(((int64_t)sizeof(int64_t)))));
        memcpy(((void *)((&(v_y)))), v_b, ((size_t)(((int64_t)sizeof(int64_t)))));
        _lin_b1 = (v_x == v_y);
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

uint64_t lin_hash_str(void * v_key) {
    uint64_t _lin_b1 = {0};
    {
        lin_T_RtString * v_s = ((lin_T_RtString *)(v_key));
        uint64_t v_h = ((uint64_t)14695981039346656037ULL);
        uint8_t * v_p = ((uint8_t *)((v_s)->f_data));
        int64_t v_n = (v_s)->f_len;
        int64_t v_i = ((int64_t)0);
        while ((v_i < v_n)) {
            v_h = (v_h ^ ((uint64_t)(((v_p)[v_i]))));
            v_h = (v_h * ((uint64_t)1099511628211ULL));
            v_i += ((int64_t)1);
        }
        _lin_b1 = v_h;
    }
    uint64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_eq_str_ptr(void * v_a, void * v_b) {
    bool _lin_b1 = {0};
    {
        lin_T_RtString * v_x = ((lin_T_RtString *)(v_a));
        lin_T_RtString * v_y = ((lin_T_RtString *)(v_b));
        if (((v_x)->f_len != (v_y)->f_len)) {
            bool _lin_ret = false;
            return _lin_ret;
        }
        if ((((v_x)->f_len == ((int64_t)0)) || (((int64_t)(uintptr_t)((v_x)->f_data)) == ((int64_t)(uintptr_t)((v_y)->f_data))))) {
            bool _lin_ret = true;
            return _lin_ret;
        }
        uint8_t * v_px = ((uint8_t *)((v_x)->f_data));
        uint8_t * v_py = ((uint8_t *)((v_y)->f_data));
        int64_t v_i = ((int64_t)0);
        while ((v_i < (v_x)->f_len)) {
            if ((((v_px)[v_i]) != ((v_py)[v_i]))) {
                bool _lin_ret = false;
                return _lin_ret;
            }
            v_i += ((int64_t)1);
        }
        _lin_b1 = true;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtMap * lin_map_new_traced2(size_t v_keySizeIn, size_t v_valSize, lin_CF_CFunc_Fn_RawPtr__CVoid__U64 v_hashFn, lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool v_eqFn, int v_keyKind, lin_T_RtTypeDesc * v_keyDesc, int v_valKind, lin_T_RtTypeDesc * v_valDesc) {
    lin_T_RtMap * _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtMap * v_mPtr = ((lin_T_RtMap *)(lin_fn_GcAllocRaw((&(lin_g_gMapDesc)), ((size_t)(((int64_t)sizeof(lin_T_RtMap)))))));
        size_t _lin_b2 = {0};
        if ((((int64_t)(v_keySizeIn)) > ((int64_t)0))) {
            _lin_b2 = v_keySizeIn;
        } else {
            _lin_b2 = ((size_t)(((int64_t)1)));
        }
        size_t v_ksz = _lin_b2;
        (*(v_mPtr)) = ((lin_T_RtMap){ .f_states = ((uint8_t *)NULL), .f_keys = ((uint8_t *)NULL), .f_vals = ((uint8_t *)NULL), .f_len = ((int64_t)0), .f_cap = ((int64_t)0), .f_keySize = v_ksz, .f_valSize = v_valSize, .f_hash = v_hashFn, .f_eq = v_eqFn, .f_keyKind = v_keyKind, .f_keyDesc = v_keyDesc, .f_valKind = v_valKind, .f_valDesc = v_valDesc });
        lin_fn_MapAllocBuckets(v_mPtr, ((int64_t)16));
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = v_mPtr;
    }
    lin_T_RtMap * _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtMap * lin_map_new_traced(size_t v_keySizeIn, size_t v_valSize, lin_CF_CFunc_Fn_RawPtr__CVoid__U64 v_hashFn, lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool v_eqFn, int v_keyKind, int v_valKind, lin_T_RtTypeDesc * v_valDesc) {
    lin_T_RtMap * _lin_ret = lin_map_new_traced2(v_keySizeIn, v_valSize, v_hashFn, v_eqFn, v_keyKind, ((lin_T_RtTypeDesc *)NULL), v_valKind, v_valDesc);
    return _lin_ret;
}

lin_T_RtMap * lin_map_new(size_t v_keySize, size_t v_valSize, lin_CF_CFunc_Fn_RawPtr__CVoid__U64 v_hashFn, lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Bool v_eqFn) {
    lin_T_RtMap * _lin_ret = lin_map_new_traced(v_keySize, v_valSize, v_hashFn, v_eqFn, lin_c_ELEM_RAW, lin_c_ELEM_RAW, ((lin_T_RtTypeDesc *)NULL));
    return _lin_ret;
}

void lin_map_set(lin_T_RtMap * v_mPtr, void * v_key, void * v_val) {
    {
        lin_T_RtMap v_m = (*(v_mPtr));
        if (((((v_m).f_len + ((int64_t)1)) * ((int64_t)10)) >= ((v_m).f_cap * ((int64_t)7)))) {
            lin_fn_MapRehash(v_mPtr, ((v_m).f_cap * ((int64_t)2)));
            v_m = (*(v_mPtr));
        }
        uint64_t v_mask = ((uint64_t)(((v_m).f_cap - ((int64_t)1))));
        uint64_t v_idx = (((v_m).f_hash)(v_key) & v_mask);
        int64_t v_ksz = ((int64_t)((v_m).f_keySize));
        int64_t v_vsz = ((int64_t)((v_m).f_valSize));
        int64_t v_firstTomb = (-((int64_t)1));
        int64_t v_step = ((int64_t)0);
        while ((v_step < (v_m).f_cap)) {
            int64_t v_slot = ((int64_t)(((v_idx + ((uint64_t)(v_step))) & v_mask)));
            uint8_t v_st = (((v_m).f_states)[v_slot]);
            if ((v_st == ((uint8_t)(((int64_t)0))))) {
                int64_t _lin_b1 = {0};
                if ((v_firstTomb >= ((int64_t)0))) {
                    _lin_b1 = v_firstTomb;
                } else {
                    _lin_b1 = v_slot;
                }
                int64_t v_dst = _lin_b1;
                (((v_m).f_states)[v_dst]) = ((uint8_t)(((int64_t)1)));
                memcpy(((void *)((((v_m).f_keys) + ((v_ksz * v_dst))))), v_key, (v_m).f_keySize);
                if (((v_vsz == ((int64_t)8)) && (!(((v_val) == NULL))))) {
                    (*(((int64_t *)((((v_m).f_vals) + ((((int64_t)8) * v_dst))))))) = (*(((int64_t *)(v_val))));
                } else {
                    if (((v_vsz > ((int64_t)0)) && (!(((v_val) == NULL))))) {
                        memcpy(((void *)((((v_m).f_vals) + ((v_vsz * v_dst))))), v_val, (v_m).f_valSize);
                    }
                }
                (v_m).f_len += ((int64_t)1);
                (*(v_mPtr)) = v_m;
                return;
            }
            if ((v_st == ((uint8_t)(((int64_t)2))))) {
                if ((v_firstTomb < ((int64_t)0))) {
                    v_firstTomb = v_slot;
                }
                v_step += ((int64_t)1);
                continue;
            }
            if (((v_m).f_eq)(((void *)((((v_m).f_keys) + ((v_ksz * v_slot))))), v_key)) {
                if (((v_vsz == ((int64_t)8)) && (!(((v_val) == NULL))))) {
                    (*(((int64_t *)((((v_m).f_vals) + ((((int64_t)8) * v_slot))))))) = (*(((int64_t *)(v_val))));
                } else {
                    if (((v_vsz > ((int64_t)0)) && (!(((v_val) == NULL))))) {
                        memcpy(((void *)((((v_m).f_vals) + ((v_vsz * v_slot))))), v_val, (v_m).f_valSize);
                    }
                }
                return;
            }
            v_step += ((int64_t)1);
        }
        if ((v_firstTomb >= ((int64_t)0))) {
            (((v_m).f_states)[v_firstTomb]) = ((uint8_t)(((int64_t)1)));
            memcpy(((void *)((((v_m).f_keys) + ((v_ksz * v_firstTomb))))), v_key, (v_m).f_keySize);
            if (((v_vsz > ((int64_t)0)) && (!(((v_val) == NULL))))) {
                memcpy(((void *)((((v_m).f_vals) + ((v_vsz * v_firstTomb))))), v_val, (v_m).f_valSize);
            }
            (v_m).f_len += ((int64_t)1);
            (*(v_mPtr)) = v_m;
            lin_fn_MapRehash(v_mPtr, (v_m).f_cap);
        }
    }
}

bool lin_map_get(lin_T_RtMap * v_mPtr, void * v_key, void * v_outVal) {
    int64_t v_slot = lin_fn_MapFind(v_mPtr, v_key);
    if ((v_slot < ((int64_t)0))) {
        bool _lin_ret = false;
        return _lin_ret;
    }
    bool _lin_b1 = {0};
    {
        lin_T_RtMap v_m = (*(v_mPtr));
        int64_t v_vsz = ((int64_t)((v_m).f_valSize));
        if (((v_vsz == ((int64_t)8)) && (!(((v_outVal) == NULL))))) {
            (*(((int64_t *)(v_outVal)))) = (*(((int64_t *)((((v_m).f_vals) + ((((int64_t)8) * v_slot)))))));
        } else {
            if (((v_vsz > ((int64_t)0)) && (!(((v_outVal) == NULL))))) {
                memcpy(v_outVal, ((void *)((((v_m).f_vals) + ((v_vsz * v_slot))))), (v_m).f_valSize);
            }
        }
        _lin_b1 = true;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_map_has(lin_T_RtMap * v_mPtr, void * v_key) {
    bool _lin_ret = (lin_fn_MapFind(v_mPtr, v_key) >= ((int64_t)0));
    return _lin_ret;
}

bool lin_map_delete(lin_T_RtMap * v_mPtr, void * v_key) {
    int64_t v_slot = lin_fn_MapFind(v_mPtr, v_key);
    if ((v_slot < ((int64_t)0))) {
        bool _lin_ret = false;
        return _lin_ret;
    }
    bool _lin_b1 = {0};
    {
        lin_T_RtMap v_m = (*(v_mPtr));
        (((v_m).f_states)[v_slot]) = ((uint8_t)(((int64_t)2)));
        (v_m).f_len -= ((int64_t)1);
        (*(v_mPtr)) = v_m;
        _lin_b1 = true;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

int64_t lin_map_len(lin_T_RtMap * v_mPtr) {
    int64_t _lin_ret = (v_mPtr)->f_len;
    return _lin_ret;
}

int64_t lin_map_cap(lin_T_RtMap * v_mPtr) {
    int64_t _lin_ret = (v_mPtr)->f_cap;
    return _lin_ret;
}

bool lin_map_entry_at(lin_T_RtMap * v_mPtr, int64_t v_idx, void * v_outKey, void * v_outVal) {
    bool _lin_b1 = {0};
    {
        lin_T_RtMap v_m = (*(v_mPtr));
        if (((v_idx < ((int64_t)0)) || (v_idx >= (v_m).f_cap))) {
            bool _lin_ret = false;
            return _lin_ret;
        }
        if (((((v_m).f_states)[v_idx]) != ((uint8_t)(((int64_t)1))))) {
            bool _lin_ret = false;
            return _lin_ret;
        }
        int64_t v_ksz = ((int64_t)((v_m).f_keySize));
        int64_t v_vsz = ((int64_t)((v_m).f_valSize));
        if (((v_ksz > ((int64_t)0)) && (!(((v_outKey) == NULL))))) {
            memcpy(v_outKey, ((void *)((((v_m).f_keys) + ((v_ksz * v_idx))))), (v_m).f_keySize);
        }
        if (((v_vsz > ((int64_t)0)) && (!(((v_outVal) == NULL))))) {
            memcpy(v_outVal, ((void *)((((v_m).f_vals) + ((v_vsz * v_idx))))), (v_m).f_valSize);
        }
        _lin_b1 = true;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

size_t lin_defer_mark(void) {
    size_t _lin_ret = lin_g_gDeferTopOff;
    return _lin_ret;
}

void lin_defer_push(lin_CF_CFunc_Fn_RawPtr__CVoid__Unit v_fn, lin_CF_CFunc_Fn_RawPtr__CVoid__Unit v_trace, void * v_env, size_t v_envSize) {
    {
        if (((lin_g_gDeferBuf) == NULL)) {
            lin_g_gDeferBuf = ((uint8_t *)((lin_g_gDeferInline).data));
            lin_g_gDeferCap = ((size_t)(((int64_t)4096)));
            lin_g_gDeferUsed = ((size_t)(((int64_t)16)));
            lin_g_gDeferTopOff = ((size_t)(((int64_t)0)));
        } else {
            if ((((int64_t)(lin_g_gDeferUsed)) < ((int64_t)16))) {
                lin_g_gDeferUsed = ((size_t)(((int64_t)16)));
            }
        }
        int64_t v_esz = ((int64_t)(v_envSize));
        int64_t v_alignedEnv = ((((v_esz + ((int64_t)15))) / (((int64_t)16))) * ((int64_t)16));
        int64_t v_entrySize = ((int64_t)sizeof(lin_T_RtDeferEntry));
        int64_t v_stride = (v_entrySize + v_alignedEnv);
        int64_t v_usedI = ((int64_t)(lin_g_gDeferUsed));
        int64_t v_capI = ((int64_t)(lin_g_gDeferCap));
        if (((v_usedI + v_stride) > v_capI)) {
            int64_t v_ncap = (v_capI * ((int64_t)2));
            while ((v_ncap < (v_usedI + v_stride))) {
                v_ncap *= ((int64_t)2);
            }
            uint8_t * v_inlinePtr = ((uint8_t *)((lin_g_gDeferInline).data));
            if ((((int64_t)(uintptr_t)(lin_g_gDeferBuf)) == ((int64_t)(uintptr_t)(v_inlinePtr)))) {
                uint8_t * v_nbuf = ((uint8_t *)(calloc(((size_t)(((int64_t)1))), ((size_t)(v_ncap)))));
                if (((v_nbuf) == NULL)) {
                    char * v_errMsg = ((char *)"lin runtime: out of defer stack memory\n");
                    lin_plat_write_stderr(v_errMsg, ((int64_t)(strlen(v_errMsg))), false);
                    abort();
                }
                memcpy(((void *)(v_nbuf)), ((void *)(v_inlinePtr)), lin_g_gDeferUsed);
                lin_g_gDeferBuf = v_nbuf;
            } else {
                uint8_t * v_nbuf = ((uint8_t *)(realloc(((void *)(lin_g_gDeferBuf)), ((size_t)(v_ncap)))));
                if (((v_nbuf) == NULL)) {
                    char * v_errMsg = ((char *)"lin runtime: out of defer stack memory\n");
                    lin_plat_write_stderr(v_errMsg, ((int64_t)(strlen(v_errMsg))), false);
                    abort();
                }
                lin_g_gDeferBuf = v_nbuf;
            }
            lin_g_gDeferCap = ((size_t)(v_ncap));
        }
        size_t v_off = lin_g_gDeferUsed;
        lin_T_RtDeferEntry * v_entryPtr = ((lin_T_RtDeferEntry *)(((lin_g_gDeferBuf) + (((int64_t)(v_off))))));
        (*(v_entryPtr)) = ((lin_T_RtDeferEntry){ .f_fn = v_fn, .f_trace = v_trace, .f_prevTopOff = lin_g_gDeferTopOff, .f_prevUsed = v_off, .f_envSize = v_envSize, .f_pad = ((size_t)(((int64_t)0))) });
        if (((!(((v_env) == NULL))) && (v_esz > ((int64_t)0)))) {
            void * v_dstEnv = ((void *)(((v_entryPtr) + (((int64_t)1)))));
            memcpy(v_dstEnv, v_env, v_envSize);
        }
        lin_g_gDeferTopOff = v_off;
        lin_g_gDeferUsed = ((size_t)((v_usedI + v_stride)));
    }
}

void lin_defer_run_until(size_t v_mark) {
    {
        while (((((int64_t)(lin_g_gDeferTopOff)) != ((int64_t)(v_mark))) && (((int64_t)(lin_g_gDeferTopOff)) != ((int64_t)0)))) {
            size_t v_off = lin_g_gDeferTopOff;
            lin_T_RtDeferEntry v_cur = (*(((lin_T_RtDeferEntry *)(((lin_g_gDeferBuf) + (((int64_t)(v_off))))))));
            void * _lin_b1 = {0};
            if ((((int64_t)((v_cur).f_envSize)) > ((int64_t)0))) {
                _lin_b1 = ((void *)(((((lin_g_gDeferBuf) + (((int64_t)(v_off))))) + (((int64_t)sizeof(lin_T_RtDeferEntry))))));
            } else {
                _lin_b1 = ((void *)NULL);
            }
            void * v_envPtr = _lin_b1;
            lin_g_gDeferTopOff = (v_cur).f_prevTopOff;
            if ((!((((v_cur).f_fn) == NULL)))) {
                ((v_cur).f_fn)(v_envPtr);
            }
            if ((((int64_t)(lin_g_gDeferTopOff)) == ((int64_t)((v_cur).f_prevTopOff)))) {
                lin_g_gDeferUsed = (v_cur).f_prevUsed;
            }
        }
    }
}

size_t lin_rt_defer_used(void) {
    size_t _lin_ret = lin_g_gDeferUsed;
    return _lin_ret;
}

void lin_rt_defer_restore(size_t v_topOff, size_t v_used) {
    {
        lin_g_gDeferTopOff = v_topOff;
        if ((!(((lin_g_gDeferBuf) == NULL)))) {
            size_t _lin_b1 = {0};
            if ((((int64_t)(v_used)) >= ((int64_t)16))) {
                _lin_b1 = v_used;
            } else {
                _lin_b1 = ((size_t)(((int64_t)16)));
            }
            lin_g_gDeferUsed = _lin_b1;
        }
    }
}

void lin_gc_mark(void * v_payload) {
    lin_fn_GcMarkPtr(v_payload);
}

void lin_gc_mark_str(lin_T_RtString v_s) {
    {
        if ((((v_s).f_heap != ((uint8_t)(((int64_t)0)))) && (!((((v_s).f_data) == NULL))))) {
            lin_fn_GcMarkPtr(((void *)((v_s).f_data)));
        }
    }
}

void lin_gc_trace_str(void * v_raw) {
    {
        lin_gc_mark_str((*(((lin_T_RtString *)(v_raw)))));
    }
}

void lin_gc_collect(void) {
    {
        lin_plat_gc_lock();
        if ((((int64_t)(lin_g_gActiveThreads)) == ((int64_t)0))) {
            lin_fn_GcCollectLocked();
        }
        lin_plat_gc_unlock();
    }
}

void * lin_gc_alloc(lin_T_RtTypeDesc * v_desc) {
    void * _lin_b1 = {0};
    {
        int64_t _lin_b2 = {0};
        if ((!(((v_desc) == NULL)))) {
            _lin_b2 = ((int64_t)((v_desc)->f_size));
        } else {
            _lin_b2 = ((int64_t)0);
        }
        int64_t v_sz = _lin_b2;
        if ((v_sz == ((int64_t)0))) {
            v_sz = ((int64_t)1);
        }
        _lin_b1 = lin_fn_GcAllocRaw(v_desc, ((size_t)(v_sz)));
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_gc_shutdown(void) {
    {
        lin_T_RtGcHeader * v_cur = lin_g_gGcHead;
        while ((!(((v_cur) == NULL)))) {
            lin_T_RtGcHeader * v_next = (v_cur)->f_next;
            free(((void *)(v_cur)));
            v_cur = v_next;
        }
        lin_g_gGcHead = ((lin_T_RtGcHeader *)NULL);
        lin_g_gGcLiveBytes = ((size_t)(((int64_t)0)));
        lin_g_gGcLiveCount = ((size_t)(((int64_t)0)));
        lin_fn_DeferCleanupThread();
    }
}

size_t lin_gc_live_objects(void) {
    size_t _lin_ret = lin_g_gGcLiveCount;
    return _lin_ret;
}

int lin_rt_gc_inhibit_get(void) {
    int _lin_ret = lin_g_gGcInhibit;
    return _lin_ret;
}

void lin_rt_gc_inhibit_set(int v_v) {
    {
        lin_g_gGcInhibit = v_v;
    }
}

void * lin_rt_gc_alloc_bytes(size_t v_sz) {
    void * _lin_ret = lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), v_sz);
    return _lin_ret;
}

_Noreturn void lin_os_exit(int64_t v_code) {
    lin_gc_shutdown();
    exit(((int)(v_code)));
}

_Noreturn void lin_panic(lin_T_RtString v_msg) {
    {
        lin_T_RtGcRootFrame * v_savedTop = ((lin_T_RtGcRootFrame *)NULL);
        size_t v_savedDeferTop = ((size_t)(((int64_t)0)));
        size_t v_savedDeferUsed = ((size_t)(((int64_t)0)));
        int v_savedInhibit = ((int)(((int64_t)0)));
        void * v_rf = lin_plat_try_recover_unwind((v_msg).f_data, (v_msg).f_len, (&(v_savedTop)), (&(v_savedDeferTop)), (&(v_savedDeferUsed)), (&(v_savedInhibit)));
        if ((!(((v_rf) == NULL)))) {
            lin_defer_run_until(v_savedDeferTop);
            lin_rt_defer_restore(v_savedDeferTop, v_savedDeferUsed);
            lin_gc_top_frame = v_savedTop;
            lin_g_gGcInhibit = v_savedInhibit;
            lin_plat_recover_longjmp(v_rf);
        }
        if (lin_plat_test_active()) {
            lin_test_fail(v_msg);
        }
        lin_defer_run_until(((size_t)(((int64_t)0))));
        lin_plat_write_panic((v_msg).f_data, (v_msg).f_len);
        lin_gc_shutdown();
        exit(((int)(((int64_t)1))));
    }
}

void lin_assert(bool v_cond, lin_T_RtString v_msg) {
    if ((!(v_cond))) {
        lin_test_fail(v_msg);
    }
}

void lin_assert_eq_i64(int64_t v_actual, int64_t v_expected) {
    if ((v_actual != v_expected)) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"AssertEq failed: actual=%lld, expected=%lld"), ((long long)(v_actual)), ((long long)(v_expected)));
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_eq_f64(double v_actual, double v_expected) {
    if ((v_actual != v_expected)) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"AssertEq failed: actual=%g, expected=%g"), v_actual, v_expected);
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_eq_bool(bool v_actual, bool v_expected) {
    if ((v_actual != v_expected)) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            char * _lin_b1 = {0};
            if (v_actual) {
                _lin_b1 = ((char *)"true");
            } else {
                _lin_b1 = ((char *)"false");
            }
            char * v_astr = _lin_b1;
            char * _lin_b2 = {0};
            if (v_expected) {
                _lin_b2 = ((char *)"true");
            } else {
                _lin_b2 = ((char *)"false");
            }
            char * v_estr = _lin_b2;
            snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"AssertEq failed: actual=%s, expected=%s"), v_astr, v_estr);
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_eq_str(lin_T_RtString v_actual, lin_T_RtString v_expected) {
    if ((!(lin_fn_RtStrEq(v_actual, v_expected)))) {
        {
            lin_Arr_CChar_512 v_buf = ((lin_Arr_CChar_512){0});
            char * v_p = ((char *)((v_buf).data));
            int _lin_b1 = {0};
            if (((v_actual).f_len > ((int64_t)180))) {
                _lin_b1 = ((int)(((int64_t)180)));
            } else {
                _lin_b1 = ((int)((v_actual).f_len));
            }
            int v_alen = _lin_b1;
            int _lin_b2 = {0};
            if (((v_expected).f_len > ((int64_t)180))) {
                _lin_b2 = ((int)(((int64_t)180)));
            } else {
                _lin_b2 = ((int)((v_expected).f_len));
            }
            int v_elen = _lin_b2;
            char * _lin_b3 = {0};
            if ((!((((v_actual).f_data) == NULL)))) {
                _lin_b3 = (v_actual).f_data;
            } else {
                _lin_b3 = ((char *)"");
            }
            char * v_ap = _lin_b3;
            char * _lin_b4 = {0};
            if ((!((((v_expected).f_data) == NULL)))) {
                _lin_b4 = (v_expected).f_data;
            } else {
                _lin_b4 = ((char *)"");
            }
            char * v_ep = _lin_b4;
            snprintf(v_p, ((size_t)(((int64_t)512))), ((char *)"AssertEq failed: actual=\"%.*s\", expected=\"%.*s\""), v_alen, v_ap, v_elen, v_ep);
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_ne_i64(int64_t v_actual, int64_t v_expected) {
    if ((v_actual == v_expected)) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"AssertNe failed: both equal %lld"), ((long long)(v_actual)));
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_ne_f64(double v_actual, double v_expected) {
    if ((v_actual == v_expected)) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"AssertNe failed: both equal %g"), v_actual);
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_ne_bool(bool v_actual, bool v_expected) {
    if ((v_actual == v_expected)) {
        {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            char * _lin_b1 = {0};
            if (v_actual) {
                _lin_b1 = ((char *)"true");
            } else {
                _lin_b1 = ((char *)"false");
            }
            char * v_astr = _lin_b1;
            snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"AssertNe failed: both equal %s"), v_astr);
            lin_fn_TestFailCstr(v_p);
        }
    }
}

void lin_assert_ne_str(lin_T_RtString v_actual, lin_T_RtString v_expected) {
    if (lin_fn_RtStrEq(v_actual, v_expected)) {
        {
            lin_Arr_CChar_512 v_buf = ((lin_Arr_CChar_512){0});
            char * v_p = ((char *)((v_buf).data));
            int _lin_b1 = {0};
            if (((v_actual).f_len > ((int64_t)200))) {
                _lin_b1 = ((int)(((int64_t)200)));
            } else {
                _lin_b1 = ((int)((v_actual).f_len));
            }
            int v_alen = _lin_b1;
            char * _lin_b2 = {0};
            if ((!((((v_actual).f_data) == NULL)))) {
                _lin_b2 = (v_actual).f_data;
            } else {
                _lin_b2 = ((char *)"");
            }
            char * v_ap = _lin_b2;
            snprintf(v_p, ((size_t)(((int64_t)512))), ((char *)"AssertNe failed: both equal \"%.*s\""), v_alen, v_ap);
            lin_fn_TestFailCstr(v_p);
        }
    }
}

lin_T_RtString lin_test_temp_dir(lin_T_RtString v_testName) {
    lin_T_RtString _lin_b1 = {0};
    {
        if (((v_testName).f_len < ((int64_t)0))) {
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        lin_g_gTestTmpSeq += ((int64_t)1);
        lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
        char * v_p = ((char *)((v_buf).data));
        int64_t v_len = ((int64_t)(snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)".lin/tmp/t_%lld"), ((long long)(lin_g_gTestTmpSeq)))));
        char * v_heap = lin_fn_GcAllocRawBytes((v_len + ((int64_t)1)));
        memcpy(((void *)(v_heap)), ((void *)(v_p)), ((size_t)((v_len + ((int64_t)1)))));
        lin_T_RtString v_dir = lin_fn_RtStrHeap(v_heap, v_len);
        lin_os_mkdir_all(v_dir);
        _lin_b1 = v_dir;
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_bench_keep(void * v_p) {
    {
        lin_g_gBenchSink = v_p;
        __asm__ volatile("" : : : "memory");
        (void)0;
    }
}

void lin_plat_gc_lock(void) {
    {
        pthread_once(((void *)(((uint64_t *)((lin_g_gUnixGcOnce).data)))), ((lin_CF_CFunc_Fn__Unit)lin_fn_UnixInitGcMutex));
        pthread_mutex_lock(((void *)(((uint64_t *)((lin_g_gUnixGcMutex).data)))));
    }
}

void lin_plat_gc_unlock(void) {
    {
        pthread_mutex_unlock(((void *)(((uint64_t *)((lin_g_gUnixGcMutex).data)))));
    }
}

void lin_plat_write_stdout(char * v_data, int64_t v_len, bool v_nl) {
    lin_fn_UnixWriteFdRaw(((int)(((int64_t)1))), v_data, v_len, v_nl);
}

void lin_plat_write_stderr(char * v_data, int64_t v_len, bool v_nl) {
    lin_fn_UnixWriteFdRaw(((int)(((int64_t)2))), v_data, v_len, v_nl);
}

void lin_plat_write_panic(char * v_data, int64_t v_len) {
    {
        char * v_prefix = ((char *)"panic: ");
        lin_plat_write_stderr(v_prefix, ((int64_t)7), false);
        lin_plat_write_stderr(v_data, v_len, true);
    }
}

void lin_plat_flush_stdout(void) {
    {
        fflush(((void *)NULL));
    }
}

void lin_os_write_stdout(lin_T_RtString v_s) {
    {
        lin_plat_write_stdout((v_s).f_data, (v_s).f_len, false);
        fflush(((void *)NULL));
    }
}

lin_T_RtString lin_os_read_stdin_line(void) {
    lin_T_RtString _lin_b1 = {0};
    {
        int64_t v_cap = ((int64_t)128);
        int64_t v_len = ((int64_t)0);
        uint8_t * v_buf = ((uint8_t *)(calloc(((size_t)(((int64_t)1))), ((size_t)(v_cap)))));
        if (((v_buf) == NULL)) {
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        uint8_t v_b = ((uint8_t)(((int64_t)0)));
        while (lin_fn_PlatReadStdinByte((&(v_b)))) {
            if (((v_len + ((int64_t)1)) >= v_cap)) {
                int64_t v_ncap = (v_cap * ((int64_t)2));
                uint8_t * v_nbuf = ((uint8_t *)(realloc(((void *)(v_buf)), ((size_t)(v_ncap)))));
                if (((v_nbuf) == NULL)) {
                    break;
                }
                v_buf = v_nbuf;
                v_cap = v_ncap;
            }
            ((v_buf)[v_len]) = v_b;
            v_len += ((int64_t)1);
            if ((v_b == ((uint8_t)(((int64_t)10))))) {
                break;
            }
        }
        lin_T_RtString v_out = lin_str_from_bytes(v_buf, v_len);
        free(((void *)(v_buf)));
        _lin_b1 = v_out;
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_os_read_stdin_bytes(int64_t v_n) {
    if ((v_n <= ((int64_t)0))) {
        lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
        return _lin_ret;
    }
    lin_T_RtString _lin_b1 = {0};
    {
        fflush(((void *)NULL));
        uint8_t * v_buf = ((uint8_t *)(calloc(((size_t)(((int64_t)1))), ((size_t)(v_n)))));
        if (((v_buf) == NULL)) {
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        int64_t v_got = lin_fn_PlatReadStdinExact(v_buf, v_n);
        lin_T_RtString v_out = lin_str_from_bytes(v_buf, v_got);
        free(((void *)(v_buf)));
        _lin_b1 = v_out;
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_set_args(int v_argc, char * * v_argv) {
    {
        lin_g_gArgc = v_argc;
        lin_g_gArgv = v_argv;
    }
    lin_fn_PlatInitConsoleUtf8();
}

lin_T_RtList * lin_os_args(void) {
    lin_T_RtList * _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        int64_t _lin_b2 = {0};
        if ((((int64_t)(lin_g_gArgc)) > ((int64_t)0))) {
            _lin_b2 = ((int64_t)(lin_g_gArgc));
        } else {
            _lin_b2 = ((int64_t)1);
        }
        int64_t v_cap = _lin_b2;
        lin_T_RtList * v_out = lin_list_new_traced(((size_t)(((int64_t)sizeof(lin_T_RtString)))), v_cap, lin_c_ELEM_STR, ((lin_T_RtTypeDesc *)NULL));
        int64_t v_i = ((int64_t)0);
        while ((v_i < ((int64_t)(lin_g_gArgc)))) {
            char * v_argPtr = ((lin_g_gArgv)[v_i]);
            lin_T_RtString v_s = lin_str_from_cstr(((uint8_t *)(v_argPtr)));
            lin_fn_ListPushRtString(v_out, v_s);
            v_i += ((int64_t)1);
        }
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = v_out;
    }
    lin_T_RtList * _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_os_env(lin_T_RtString v_name) {
    lin_T_RtString _lin_b1 = {0};
    {
        uint8_t * v_cname = lin_str_to_cstr(v_name);
        char * v_val = getenv(((char *)(v_cname)));
        free(((void *)(v_cname)));
        _lin_b1 = lin_str_from_cstr(((uint8_t *)(v_val)));
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_os_read_file(lin_T_RtString v_path) {
    lin_T_RtString _lin_b1 = {0};
    {
        uint8_t * v_cpath = lin_str_to_cstr(v_path);
        void * v_fp = fopen(((char *)(v_cpath)), ((char *)"rb"));
        free(((void *)(v_cpath)));
        if (((v_fp) == NULL)) {
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        fseek(v_fp, ((long)(((int64_t)0))), ((int)(((int64_t)2))));
        int64_t v_sz = ((int64_t)(ftell(v_fp)));
        fseek(v_fp, ((long)(((int64_t)0))), ((int)(((int64_t)0))));
        if ((v_sz <= ((int64_t)0))) {
            fclose(v_fp);
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        uint8_t * v_tmp = ((uint8_t *)(calloc(((size_t)(((int64_t)1))), ((size_t)(v_sz)))));
        if (((v_tmp) == NULL)) {
            fclose(v_fp);
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        int64_t v_n = ((int64_t)(fread(((void *)(v_tmp)), ((size_t)(((int64_t)1))), ((size_t)(v_sz)), v_fp)));
        fclose(v_fp);
        lin_T_RtString v_out = lin_str_from_bytes(v_tmp, v_n);
        free(((void *)(v_tmp)));
        _lin_b1 = v_out;
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_os_write_file(lin_T_RtString v_path, lin_T_RtString v_content) {
    bool _lin_b1 = {0};
    {
        uint8_t * v_cpath = lin_str_to_cstr(v_path);
        void * v_fp = fopen(((char *)(v_cpath)), ((char *)"wb"));
        free(((void *)(v_cpath)));
        if (((v_fp) == NULL)) {
            bool _lin_ret = false;
            return _lin_ret;
        }
        bool v_ok = true;
        if ((((v_content).f_len > ((int64_t)0)) && (!((((v_content).f_data) == NULL))))) {
            int64_t v_n = ((int64_t)(fwrite(((void *)((v_content).f_data)), ((size_t)(((int64_t)1))), ((size_t)((v_content).f_len)), v_fp)));
            v_ok = (v_n == (v_content).f_len);
        }
        fclose(v_fp);
        _lin_b1 = v_ok;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

void * lin_fs_open(lin_T_RtString v_path, lin_T_RtString v_mode) {
    void * _lin_b1 = {0};
    {
        uint8_t * v_cpath = lin_str_to_cstr(v_path);
        uint8_t * v_cmode = lin_str_to_cstr(v_mode);
        void * v_fp = fopen(((char *)(v_cpath)), ((char *)(v_cmode)));
        free(((void *)(v_cpath)));
        free(((void *)(v_cmode)));
        _lin_b1 = v_fp;
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

int64_t lin_fs_write(void * v_fp, lin_T_RtString v_content) {
    if (((v_fp) == NULL)) {
        int64_t _lin_ret = (-((int64_t)1));
        return _lin_ret;
    }
    if ((((v_content).f_len <= ((int64_t)0)) || (((v_content).f_data) == NULL))) {
        int64_t _lin_ret = ((int64_t)0);
        return _lin_ret;
    }
    int64_t _lin_b1 = {0};
    {
        _lin_b1 = ((int64_t)(fwrite(((void *)((v_content).f_data)), ((size_t)(((int64_t)1))), ((size_t)((v_content).f_len)), v_fp)));
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_fs_read_chunk(void * v_fp, int64_t v_cap) {
    if ((((v_fp) == NULL) || (v_cap <= ((int64_t)0)))) {
        lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
        return _lin_ret;
    }
    lin_T_RtString _lin_b1 = {0};
    {
        uint8_t * v_buf = ((uint8_t *)(calloc(((size_t)(((int64_t)1))), ((size_t)(v_cap)))));
        if (((v_buf) == NULL)) {
            lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
            return _lin_ret;
        }
        int64_t v_n = ((int64_t)(fread(((void *)(v_buf)), ((size_t)(((int64_t)1))), ((size_t)(v_cap)), v_fp)));
        lin_T_RtString _lin_b2 = {0};
        if ((v_n > ((int64_t)0))) {
            _lin_b2 = lin_str_from_bytes(v_buf, v_n);
        } else {
            _lin_b2 = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
        }
        lin_T_RtString v_out = _lin_b2;
        free(((void *)(v_buf)));
        _lin_b1 = v_out;
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_fs_close(void * v_fp) {
    {
        if ((!(((v_fp) == NULL)))) {
            fclose(v_fp);
        }
    }
}

bool lin_os_is_dir(lin_T_RtString v_path) {
    bool _lin_b1 = {0};
    {
        uint8_t * v_cpath = lin_str_to_cstr(v_path);
        void * v_d = opendir(((char *)(v_cpath)));
        free(((void *)(v_cpath)));
        if ((!(((v_d) == NULL)))) {
            closedir(v_d);
            bool _lin_ret = true;
            return _lin_ret;
        }
        _lin_b1 = false;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtList * lin_os_list_dir(lin_T_RtString v_dir) {
    lin_T_RtList * _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtList * v_out = lin_list_new_traced(((size_t)(((int64_t)sizeof(lin_T_RtString)))), ((int64_t)8), lin_c_ELEM_STR, ((lin_T_RtTypeDesc *)NULL));
        uint8_t * v_cdir = lin_str_to_cstr(v_dir);
        void * v_d = opendir(((char *)(v_cdir)));
        free(((void *)(v_cdir)));
        if ((!(((v_d) == NULL)))) {
            while (true) {
                void * v_ent = readdir(v_d);
                if (((v_ent) == NULL)) {
                    break;
                }
                char * v_dName = ((char *)(((((uint8_t *)(v_ent))) + (lin_fn_UnixDirentNameOff()))));
                if ((!(lin_fn_IsDotOrDotDot(v_dName)))) {
                    lin_fn_ListPushRtString(v_out, lin_str_from_cstr(((uint8_t *)(v_dName))));
                }
            }
            closedir(v_d);
        }
        if (((v_out)->f_len > ((int64_t)1))) {
            lin_fn_PlatSortRtStrings(((lin_T_RtString *)((v_out)->f_data)), (v_out)->f_len);
        }
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = v_out;
    }
    lin_T_RtList * _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_os_mkdir_all(lin_T_RtString v_dir) {
    if (((v_dir).f_len <= ((int64_t)0))) {
        bool _lin_ret = false;
        return _lin_ret;
    }
    {
        uint8_t * v_buf = lin_str_to_cstr(v_dir);
        int64_t v_n = (v_dir).f_len;
        int64_t v_i = ((int64_t)1);
        while ((v_i < v_n)) {
            uint8_t v_ch = ((v_buf)[v_i]);
            if (((v_ch == ((uint8_t)47u)) || (v_ch == ((uint8_t)92u)))) {
                if ((!(((v_i == ((int64_t)2)) && (((v_buf)[((int64_t)1)]) == ((uint8_t)58u)))))) {
                    ((v_buf)[v_i]) = ((uint8_t)(((int64_t)0)));
                    lin_fn_PlatMkdirSingle(((char *)(v_buf)));
                    ((v_buf)[v_i]) = v_ch;
                }
            }
            v_i += ((int64_t)1);
        }
        lin_fn_PlatMkdirSingle(((char *)(v_buf)));
        free(((void *)(v_buf)));
    }
    bool _lin_ret = lin_os_is_dir(v_dir);
    return _lin_ret;
}

bool lin_os_remove(lin_T_RtString v_path) {
    bool _lin_b1 = {0};
    {
        uint8_t * v_cpath = lin_str_to_cstr(v_path);
        bool v_ok = (remove(((char *)(v_cpath))) == ((int)(((int64_t)0))));
        free(((void *)(v_cpath)));
        _lin_b1 = v_ok;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

int64_t lin_os_now_nanos(void) {
    int64_t _lin_b1 = {0};
    {
        lin_Arr_I64_2 v_ts = ((lin_Arr_I64_2){0});
        clock_gettime(((int)(((int64_t)1))), ((int64_t *)((v_ts).data)));
        _lin_b1 = ((((v_ts).data[((int64_t)0)]) * ((int64_t)1000000000)) + ((v_ts).data[((int64_t)1)]));
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

int64_t lin_os_run_cmd(lin_T_RtString v_cmd) {
    int64_t _lin_b1 = {0};
    {
        uint8_t * v_ccmd = lin_str_to_cstr(v_cmd);
        int64_t v_rc = ((int64_t)(system(((char *)(v_ccmd)))));
        free(((void *)(v_ccmd)));
        if ((v_rc < ((int64_t)0))) {
            int64_t _lin_ret = (-((int64_t)1));
            return _lin_ret;
        }
        int64_t v_sig = (v_rc & ((int64_t)0x7F));
        if ((v_sig != ((int64_t)0))) {
            int64_t _lin_ret = (((int64_t)128) + v_sig);
            return _lin_ret;
        }
        _lin_b1 = ((v_rc >> ((int64_t)8)) & ((int64_t)0xFF));
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_os_host_os(void) {
    lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)"linux"), ((int64_t)5));
    return _lin_ret;
}

lin_T_RtString lin_os_host_arch(void) {
    lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)"x86_64"), ((int64_t)6));
    return _lin_ret;
}

void lin_bench_run(char * v_name, lin_CF_CFunc_Fn__Unit v_fn) {
    {
        (v_fn)();
        int64_t v_iters = ((int64_t)1);
        int64_t v_elapsed = ((int64_t)0);
        while (true) {
            int64_t v_t0 = lin_os_now_nanos();
            int64_t v_i = ((int64_t)0);
            while ((v_i < v_iters)) {
                (v_fn)();
                v_i += ((int64_t)1);
            }
            v_elapsed = (lin_os_now_nanos() - v_t0);
            if (((v_elapsed >= ((int64_t)200000000)) || (v_iters >= ((int64_t)100000000)))) {
                break;
            }
            v_iters *= ((int64_t)2);
        }
        if ((v_elapsed <= ((int64_t)0))) {
            v_elapsed = ((int64_t)1);
        }
        int64_t v_nsPerOp = ((v_elapsed) / (v_iters));
        printf(((char *)"BENCH %-32s %10lld ops %10lld ns/op\n"), v_name, ((long long)(v_iters)), ((long long)(v_nsPerOp)));
        fflush(((void *)NULL));
    }
}

void lin_bench_iter(lin_T_RtString v_name, int64_t v_bytesPerOp, lin_CF_CFunc_Fn_RawPtr__CVoid__Unit v_fn, void * v_env) {
    {
        (v_fn)(v_env);
        int64_t v_iters = ((int64_t)1);
        int64_t v_elapsed = ((int64_t)0);
        while (true) {
            int64_t v_t0 = lin_os_now_nanos();
            int64_t v_i = ((int64_t)0);
            while ((v_i < v_iters)) {
                (v_fn)(v_env);
                v_i += ((int64_t)1);
            }
            v_elapsed = (lin_os_now_nanos() - v_t0);
            if (((v_elapsed >= ((int64_t)200000000)) || (v_iters >= ((int64_t)100000000)))) {
                break;
            }
            v_iters *= ((int64_t)2);
        }
        if ((v_elapsed <= ((int64_t)0))) {
            v_elapsed = ((int64_t)1);
        }
        int64_t v_nsPerOp = ((v_elapsed) / (v_iters));
        int _lin_b1 = {0};
        if (((v_name).f_len > ((int64_t)0))) {
            _lin_b1 = ((int)((v_name).f_len));
        } else {
            _lin_b1 = ((int)(((int64_t)0)));
        }
        int v_nLen = _lin_b1;
        char * _lin_b2 = {0};
        if ((!((((v_name).f_data) == NULL)))) {
            _lin_b2 = (v_name).f_data;
        } else {
            _lin_b2 = ((char *)"");
        }
        char * v_nPtr = _lin_b2;
        if ((v_bytesPerOp > ((int64_t)0))) {
            double v_mbPerSec = (((((double)(v_bytesPerOp)) * ((double)(v_iters))) * ((double)1000000000.0)) / (((double)1048576.0) * ((double)(v_elapsed))));
            printf(((char *)"BENCH %-32.*s %10lld ops %10lld ns/op %8.1f MB/s\n"), v_nLen, v_nPtr, ((long long)(v_iters)), ((long long)(v_nsPerOp)), v_mbPerSec);
        } else {
            printf(((char *)"BENCH %-32.*s %10lld ops %10lld ns/op\n"), v_nLen, v_nPtr, ((long long)(v_iters)), ((long long)(v_nsPerOp)));
        }
        fflush(((void *)NULL));
    }
}

void * lin_plat_mutex_create(void) {
    void * _lin_b1 = {0};
    {
        void * v_m = calloc(((size_t)(((int64_t)1))), ((size_t)(((int64_t)64))));
        if ((!(((v_m) == NULL)))) {
            pthread_mutex_init(v_m, ((void *)NULL));
        }
        _lin_b1 = v_m;
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_plat_mutex_lock(void * v_m) {
    {
        if ((!(((v_m) == NULL)))) {
            pthread_mutex_lock(v_m);
        }
    }
}

void lin_plat_mutex_unlock(void * v_m) {
    {
        if ((!(((v_m) == NULL)))) {
            pthread_mutex_unlock(v_m);
        }
    }
}

void * lin_plat_chan_create(void) {
    void * _lin_b1 = {0};
    {
        lin_T_RtUnixChanSync * v_s = ((lin_T_RtUnixChanSync *)(calloc(((size_t)(((int64_t)1))), ((size_t)(((int64_t)sizeof(lin_T_RtUnixChanSync)))))));
        if ((!(((v_s) == NULL)))) {
            pthread_mutex_init(((void *)((&((v_s)->f_mu)))), ((void *)NULL));
            pthread_cond_init(((void *)((&((v_s)->f_notEmpty)))), ((void *)NULL));
            pthread_cond_init(((void *)((&((v_s)->f_notFull)))), ((void *)NULL));
        }
        _lin_b1 = ((void *)(v_s));
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_plat_chan_lock(void * v_s) {
    {
        lin_T_RtUnixChanSync * v_p = ((lin_T_RtUnixChanSync *)(v_s));
        pthread_mutex_lock(((void *)((&((v_p)->f_mu)))));
    }
}

void lin_plat_chan_unlock(void * v_s) {
    {
        lin_T_RtUnixChanSync * v_p = ((lin_T_RtUnixChanSync *)(v_s));
        pthread_mutex_unlock(((void *)((&((v_p)->f_mu)))));
    }
}

void lin_plat_chan_wait_not_empty(void * v_s) {
    {
        lin_T_RtUnixChanSync * v_p = ((lin_T_RtUnixChanSync *)(v_s));
        pthread_cond_wait(((void *)((&((v_p)->f_notEmpty)))), ((void *)((&((v_p)->f_mu)))));
    }
}

void lin_plat_chan_wait_not_full(void * v_s) {
    {
        lin_T_RtUnixChanSync * v_p = ((lin_T_RtUnixChanSync *)(v_s));
        pthread_cond_wait(((void *)((&((v_p)->f_notFull)))), ((void *)((&((v_p)->f_mu)))));
    }
}

void lin_plat_chan_signal_not_empty(void * v_s) {
    {
        lin_T_RtUnixChanSync * v_p = ((lin_T_RtUnixChanSync *)(v_s));
        pthread_cond_signal(((void *)((&((v_p)->f_notEmpty)))));
    }
}

void lin_plat_chan_signal_not_full(void * v_s) {
    {
        lin_T_RtUnixChanSync * v_p = ((lin_T_RtUnixChanSync *)(v_s));
        pthread_cond_signal(((void *)((&((v_p)->f_notFull)))));
    }
}

void lin_plat_chan_broadcast_all(void * v_s) {
    {
        lin_T_RtUnixChanSync * v_p = ((lin_T_RtUnixChanSync *)(v_s));
        pthread_cond_broadcast(((void *)((&((v_p)->f_notEmpty)))));
        pthread_cond_broadcast(((void *)((&((v_p)->f_notFull)))));
    }
}

void * lin_plat_cond_create(void) {
    void * _lin_b1 = {0};
    {
        void * v_c = calloc(((size_t)(((int64_t)1))), ((size_t)(((int64_t)64))));
        if ((!(((v_c) == NULL)))) {
            pthread_cond_init(v_c, ((void *)NULL));
        }
        _lin_b1 = v_c;
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_plat_cond_wait(void * v_c, void * v_lock) {
    {
        if (((!(((v_c) == NULL))) && (!(((v_lock) == NULL))))) {
            pthread_cond_wait(v_c, v_lock);
        }
    }
}

void lin_plat_cond_signal(void * v_c) {
    {
        if ((!(((v_c) == NULL)))) {
            pthread_cond_signal(v_c);
        }
    }
}

void * lin_plat_thread_spawn(void * v_taskPtr) {
    void * _lin_b1 = {0};
    {
        void * v_tid = ((void *)NULL);
        int v_rc = pthread_create((&(v_tid)), ((void *)NULL), ((lin_CF_CFunc_Fn_RawPtr__CVoid__RawPtr__CVoid)lin_fn_UnixThreadEntry), v_taskPtr);
        if ((v_rc != ((int)(((int64_t)0))))) {
            void * _lin_ret = ((void *)NULL);
            return _lin_ret;
        }
        _lin_b1 = v_tid;
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_plat_thread_join(void * v_handle) {
    {
        if ((!(((v_handle) == NULL)))) {
            pthread_join(v_handle, ((void * *)NULL));
        }
    }
}

lin_T_RtString lin_str_concat(lin_T_RtString v_a, lin_T_RtString v_b) {
    lin_T_RtString _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        int64_t v_total = ((v_a).f_len + (v_b).f_len);
        char * v_buf = lin_fn_GcAllocRawBytes((v_total + ((int64_t)1)));
        if (((v_a).f_len > ((int64_t)0))) {
            memcpy(((void *)(v_buf)), ((void *)((v_a).f_data)), ((size_t)((v_a).f_len)));
        }
        if (((v_b).f_len > ((int64_t)0))) {
            memcpy(((void *)(((v_buf) + ((v_a).f_len)))), ((void *)((v_b).f_data)), ((size_t)((v_b).f_len)));
        }
        ((v_buf)[v_total]) = ((char)(((int64_t)0)));
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = lin_fn_RtStrHeap(v_buf, v_total);
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

uint8_t lin_str_byte_at(lin_T_RtString v_s, int64_t v_idx) {
    uint8_t _lin_b1 = {0};
    {
        if (((v_idx < ((int64_t)0)) || (v_idx >= (v_s).f_len))) {
            lin_Arr_CChar_128 v_buf = ((lin_Arr_CChar_128){0});
            char * v_p = ((char *)((v_buf).data));
            int v_n = snprintf(v_p, ((size_t)(((int64_t)128))), ((char *)"string index %lld out of bounds (len %lld)"), ((long long)(v_idx)), ((long long)((v_s).f_len)));
            lin_panic(lin_fn_RtStrLit(v_p, ((int64_t)(v_n))));
        }
        _lin_b1 = ((((uint8_t *)((v_s).f_data)))[v_idx]);
    }
    uint8_t _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_str_slice(lin_T_RtString v_s, int64_t v_startIn, int64_t v_endIn) {
    int64_t v_start = v_startIn;
    int64_t v_end = v_endIn;
    if ((v_start < ((int64_t)0))) {
        v_start = ((int64_t)0);
    }
    if ((v_end > (v_s).f_len)) {
        v_end = (v_s).f_len;
    }
    if ((v_start > v_end)) {
        v_start = v_end;
    }
    int64_t v_n = (v_end - v_start);
    if ((v_n == ((int64_t)0))) {
        lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
        return _lin_ret;
    }
    lin_T_RtString _lin_b1 = {0};
    {
        if (((v_s).f_heap == ((uint8_t)(((int64_t)0))))) {
            lin_T_RtString _lin_ret = lin_fn_RtStrLit((((v_s).f_data) + (v_start)), v_n);
            return _lin_ret;
        }
        char * v_buf = lin_fn_GcAllocRawBytes((v_n + ((int64_t)1)));
        memcpy(((void *)(v_buf)), ((void *)((((v_s).f_data) + (v_start)))), ((size_t)(v_n)));
        ((v_buf)[v_n]) = ((char)(((int64_t)0)));
        _lin_b1 = lin_fn_RtStrHeap(v_buf, v_n);
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_str_contains(lin_T_RtString v_s, lin_T_RtString v_sub) {
    if (((v_sub).f_len == ((int64_t)0))) {
        bool _lin_ret = true;
        return _lin_ret;
    }
    if (((v_sub).f_len > (v_s).f_len)) {
        bool _lin_ret = false;
        return _lin_ret;
    }
    bool _lin_b1 = {0};
    {
        int64_t v_i = ((int64_t)0);
        while ((v_i <= ((v_s).f_len - (v_sub).f_len))) {
            if ((memcmp(((void *)((((v_s).f_data) + (v_i)))), ((void *)((v_sub).f_data)), ((size_t)((v_sub).f_len))) == ((int)(((int64_t)0))))) {
                bool _lin_ret = true;
                return _lin_ret;
            }
            v_i += ((int64_t)1);
        }
        _lin_b1 = false;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_i64_to_str(int64_t v_n) {
    lin_T_RtString _lin_b1 = {0};
    {
        lin_Arr_CChar_32 v_tmp = ((lin_Arr_CChar_32){0});
        char * v_p = ((char *)((v_tmp).data));
        int64_t v_len = ((int64_t)(snprintf(v_p, ((size_t)(((int64_t)32))), ((char *)"%lld"), ((long long)(v_n)))));
        char * v_buf = lin_fn_GcAllocRawBytes((v_len + ((int64_t)1)));
        memcpy(((void *)(v_buf)), ((void *)(v_p)), ((size_t)((v_len + ((int64_t)1)))));
        _lin_b1 = lin_fn_RtStrHeap(v_buf, v_len);
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

void * lin_raw_alloc(int64_t v_bytes) {
    int64_t _lin_b1 = {0};
    if ((v_bytes <= ((int64_t)0))) {
        _lin_b1 = ((int64_t)1);
    } else {
        _lin_b1 = v_bytes;
    }
    int64_t v_sz = _lin_b1;
    void * _lin_ret = calloc(((size_t)(((int64_t)1))), ((size_t)(v_sz)));
    return _lin_ret;
}

void lin_raw_free(void * v_ptr) {
    free(v_ptr);
}

uint8_t * lin_str_as_raw_ptr(lin_T_RtString v_s) {
    uint8_t * _lin_ret = ((uint8_t *)((v_s).f_data));
    return _lin_ret;
}

uint8_t * lin_str_to_cstr(lin_T_RtString v_s) {
    int64_t _lin_b1 = {0};
    if (((v_s).f_len > ((int64_t)0))) {
        _lin_b1 = (v_s).f_len;
    } else {
        _lin_b1 = ((int64_t)0);
    }
    int64_t v_n = _lin_b1;
    uint8_t * _lin_b2 = {0};
    {
        uint8_t * v_buf = ((uint8_t *)(calloc(((size_t)(((int64_t)1))), ((size_t)((v_n + ((int64_t)1)))))));
        if (((v_buf) == NULL)) {
            char * v_msg = ((char *)"lin runtime: out of memory in ToCString\n");
            lin_plat_write_stderr(v_msg, ((int64_t)(strlen(v_msg))), false);
            abort();
        }
        if (((v_n > ((int64_t)0)) && (!((((v_s).f_data) == NULL))))) {
            memcpy(((void *)(v_buf)), ((void *)((v_s).f_data)), ((size_t)(v_n)));
        }
        ((v_buf)[v_n]) = ((uint8_t)(((int64_t)0)));
        _lin_b2 = v_buf;
    }
    uint8_t * _lin_ret = _lin_b2;
    return _lin_ret;
}

lin_T_RtString lin_str_from_cstr(uint8_t * v_p) {
    if (((v_p) == NULL)) {
        lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
        return _lin_ret;
    }
    lin_T_RtString _lin_b1 = {0};
    {
        int64_t v_len = ((int64_t)(strlen(((char *)(v_p)))));
        _lin_b1 = lin_str_from_bytes(v_p, v_len);
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtString lin_str_from_bytes(uint8_t * v_p, int64_t v_len) {
    if ((((v_p) == NULL) || (v_len <= ((int64_t)0)))) {
        lin_T_RtString _lin_ret = lin_fn_RtStrLit(((char *)""), ((int64_t)0));
        return _lin_ret;
    }
    lin_T_RtString _lin_b1 = {0};
    {
        char * v_buf = lin_fn_GcAllocRawBytes((v_len + ((int64_t)1)));
        memcpy(((void *)(v_buf)), ((void *)(v_p)), ((size_t)(v_len)));
        ((v_buf)[v_len]) = ((char)(((int64_t)0)));
        _lin_b1 = lin_fn_RtStrHeap(v_buf, v_len);
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtStringBuilder * lin_sb_new(void) {
    lin_T_RtStringBuilder * _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtStringBuilder * v_sb = ((lin_T_RtStringBuilder *)(lin_fn_GcAllocRaw((&(lin_g_gSbDesc)), ((size_t)(((int64_t)sizeof(lin_T_RtStringBuilder)))))));
        int64_t v_cap = ((int64_t)32);
        char * v_data = lin_fn_GcAllocRawBytes(v_cap);
        (*(v_sb)) = ((lin_T_RtStringBuilder){ .f_data = v_data, .f_len = ((int64_t)0), .f_cap = v_cap });
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = v_sb;
    }
    lin_T_RtStringBuilder * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_sb_append(lin_T_RtStringBuilder * v_sbPtr, lin_T_RtString v_s) {
    if (((v_s).f_len <= ((int64_t)0))) {
        return;
    }
    {
        lin_fn_SbGrow(v_sbPtr, (v_s).f_len);
        lin_T_RtStringBuilder v_sb = (*(v_sbPtr));
        memcpy(((void *)((((v_sb).f_data) + ((v_sb).f_len)))), ((void *)((v_s).f_data)), ((size_t)((v_s).f_len)));
        (v_sb).f_len += (v_s).f_len;
        (*(v_sbPtr)) = v_sb;
    }
}

void lin_sb_append_i64(lin_T_RtStringBuilder * v_sbPtr, int64_t v_n) {
    {
        lin_Arr_CChar_32 v_tmp = ((lin_Arr_CChar_32){0});
        char * v_p = ((char *)((v_tmp).data));
        int64_t v_len = ((int64_t)(snprintf(v_p, ((size_t)(((int64_t)32))), ((char *)"%lld"), ((long long)(v_n)))));
        lin_fn_SbAppendCstrLen(v_sbPtr, v_p, v_len);
    }
}

void lin_sb_append_u64(lin_T_RtStringBuilder * v_sbPtr, uint64_t v_n) {
    {
        lin_Arr_CChar_32 v_tmp = ((lin_Arr_CChar_32){0});
        char * v_p = ((char *)((v_tmp).data));
        int64_t v_len = ((int64_t)(snprintf(v_p, ((size_t)(((int64_t)32))), ((char *)"%llu"), ((unsigned long long)(v_n)))));
        lin_fn_SbAppendCstrLen(v_sbPtr, v_p, v_len);
    }
}

void lin_sb_append_f64(lin_T_RtStringBuilder * v_sbPtr, double v_v) {
    {
        lin_Arr_CChar_64 v_tmp = ((lin_Arr_CChar_64){0});
        char * v_p = ((char *)((v_tmp).data));
        int64_t v_len = ((int64_t)(snprintf(v_p, ((size_t)(((int64_t)64))), ((char *)"%.15g"), v_v)));
        lin_fn_SbAppendCstrLen(v_sbPtr, v_p, v_len);
    }
}

void lin_sb_append_bool(lin_T_RtStringBuilder * v_sbPtr, bool v_b) {
    if (v_b) {
        lin_fn_SbAppendCstrLen(v_sbPtr, ((char *)"true"), ((int64_t)4));
    } else {
        lin_fn_SbAppendCstrLen(v_sbPtr, ((char *)"false"), ((int64_t)5));
    }
}

void lin_sb_append_char(lin_T_RtStringBuilder * v_sbPtr, uint32_t v_c) {
    {
        lin_fn_SbGrow(v_sbPtr, ((int64_t)1));
        lin_T_RtStringBuilder v_sb = (*(v_sbPtr));
        (((v_sb).f_data)[(v_sb).f_len]) = ((char)(((uint8_t)(v_c))));
        (v_sb).f_len += ((int64_t)1);
        (*(v_sbPtr)) = v_sb;
    }
}

void lin_sb_append_rune(lin_T_RtStringBuilder * v_sbPtr, uint32_t v_cp) {
    {
        lin_Arr_CChar_4 v_buf = ((lin_Arr_CChar_4){0});
        char * v_p = ((char *)((v_buf).data));
        uint64_t v_v = ((uint64_t)(v_cp));
        int64_t v_len = ((int64_t)0);
        if ((v_v <= ((uint64_t)0x7FULL))) {
            (*(v_p)) = ((char)(((uint8_t)(v_v))));
            v_len = ((int64_t)1);
        } else {
            if ((v_v <= ((uint64_t)0x7FFULL))) {
                ((v_p)[((int64_t)0)]) = ((char)(((uint8_t)((((uint64_t)0xC0ULL) | (v_v >> ((int64_t)6)))))));
                ((v_p)[((int64_t)1)]) = ((char)(((uint8_t)((((uint64_t)0x80ULL) | (v_v & ((uint64_t)0x3FULL)))))));
                v_len = ((int64_t)2);
            } else {
                if ((v_v <= ((uint64_t)0xFFFFULL))) {
                    ((v_p)[((int64_t)0)]) = ((char)(((uint8_t)((((uint64_t)0xE0ULL) | (v_v >> ((int64_t)12)))))));
                    ((v_p)[((int64_t)1)]) = ((char)(((uint8_t)((((uint64_t)0x80ULL) | ((v_v >> ((int64_t)6)) & ((uint64_t)0x3FULL)))))));
                    ((v_p)[((int64_t)2)]) = ((char)(((uint8_t)((((uint64_t)0x80ULL) | (v_v & ((uint64_t)0x3FULL)))))));
                    v_len = ((int64_t)3);
                } else {
                    if ((v_v <= ((uint64_t)0x10FFFFULL))) {
                        ((v_p)[((int64_t)0)]) = ((char)(((uint8_t)((((uint64_t)0xF0ULL) | (v_v >> ((int64_t)18)))))));
                        ((v_p)[((int64_t)1)]) = ((char)(((uint8_t)((((uint64_t)0x80ULL) | ((v_v >> ((int64_t)12)) & ((uint64_t)0x3FULL)))))));
                        ((v_p)[((int64_t)2)]) = ((char)(((uint8_t)((((uint64_t)0x80ULL) | ((v_v >> ((int64_t)6)) & ((uint64_t)0x3FULL)))))));
                        ((v_p)[((int64_t)3)]) = ((char)(((uint8_t)((((uint64_t)0x80ULL) | (v_v & ((uint64_t)0x3FULL)))))));
                        v_len = ((int64_t)4);
                    } else {
                        (*(v_p)) = ((char)(((int64_t)63)));
                        v_len = ((int64_t)1);
                    }
                }
            }
        }
        lin_fn_SbAppendCstrLen(v_sbPtr, v_p, v_len);
    }
}

int64_t lin_sb_len(lin_T_RtStringBuilder * v_sbPtr) {
    int64_t _lin_ret = (v_sbPtr)->f_len;
    return _lin_ret;
}

lin_T_RtString lin_sb_build(lin_T_RtStringBuilder * v_sbPtr) {
    lin_T_RtString _lin_b1 = {0};
    {
        lin_T_RtStringBuilder v_sb = (*(v_sbPtr));
        char * v_buf = lin_fn_GcAllocRawBytes(((v_sb).f_len + ((int64_t)1)));
        if (((v_sb).f_len > ((int64_t)0))) {
            memcpy(((void *)(v_buf)), ((void *)((v_sb).f_data)), ((size_t)((v_sb).f_len)));
        }
        ((v_buf)[(v_sb).f_len]) = ((char)(((int64_t)0)));
        _lin_b1 = lin_fn_RtStrHeap(v_buf, (v_sb).f_len);
    }
    lin_T_RtString _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_print_i64(int64_t v_v, bool v_nl) {
    {
        if (v_nl) {
            printf(((char *)"%lld\n"), ((long long)(v_v)));
        } else {
            printf(((char *)"%lld"), ((long long)(v_v)));
        }
    }
}

void lin_print_u64(uint64_t v_v, bool v_nl) {
    {
        if (v_nl) {
            printf(((char *)"%llu\n"), ((unsigned long long)(v_v)));
        } else {
            printf(((char *)"%llu"), ((unsigned long long)(v_v)));
        }
    }
}

void lin_print_f64(double v_v, bool v_nl) {
    {
        if (v_nl) {
            printf(((char *)"%g\n"), v_v);
        } else {
            printf(((char *)"%g"), v_v);
        }
    }
}

void lin_print_bool(bool v_v, bool v_nl) {
    {
        if (v_v) {
            lin_plat_write_stdout(((char *)"true"), ((int64_t)4), v_nl);
        } else {
            lin_plat_write_stdout(((char *)"false"), ((int64_t)5), v_nl);
        }
    }
}

void lin_print_char(uint32_t v_v, bool v_nl) {
    {
        if ((((int64_t)(v_v)) < ((int64_t)0x80))) {
            if (v_nl) {
                printf(((char *)"%c\n"), ((int)(v_v)));
            } else {
                printf(((char *)"%c"), ((int)(v_v)));
            }
        } else {
            if (v_nl) {
                printf(((char *)"\\u{%X}\n"), ((unsigned int)(v_v)));
            } else {
                printf(((char *)"\\u{%X}"), ((unsigned int)(v_v)));
            }
        }
    }
}

void lin_print_str(lin_T_RtString v_s, bool v_nl) {
    lin_plat_write_stdout((v_s).f_data, (v_s).f_len, v_nl);
}

lin_T_RtMutex * lin_mutex_new_traced(size_t v_valSizeIn, void * v_initVal, int v_valKind, lin_T_RtTypeDesc * v_valDesc) {
    lin_T_RtMutex * _lin_b1 = {0};
    {
        size_t _lin_b2 = {0};
        if ((((int64_t)(v_valSizeIn)) > ((int64_t)0))) {
            _lin_b2 = v_valSizeIn;
        } else {
            _lin_b2 = ((size_t)(((int64_t)1)));
        }
        size_t v_vsz = _lin_b2;
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtMutex * v_mPtr = ((lin_T_RtMutex *)(lin_fn_GcAllocRaw((&(lin_g_gMutexDesc)), ((size_t)(((int64_t)sizeof(lin_T_RtMutex)))))));
        void * v_valBuf = lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), v_vsz);
        if ((!(((v_initVal) == NULL)))) {
            memcpy(v_valBuf, v_initVal, v_vsz);
        }
        void * v_osLock = lin_plat_mutex_create();
        (*(v_mPtr)) = ((lin_T_RtMutex){ .f_val = v_valBuf, .f_valSize = v_vsz, .f_valKind = v_valKind, .f_valDesc = v_valDesc, .f_osLock = v_osLock });
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b1 = v_mPtr;
    }
    lin_T_RtMutex * _lin_ret = _lin_b1;
    return _lin_ret;
}

lin_T_RtMutex * lin_mutex_new(void) {
    lin_T_RtMutex * _lin_ret = lin_mutex_new_traced(((size_t)(((int64_t)1))), ((void *)NULL), lin_c_ELEM_RAW, ((lin_T_RtTypeDesc *)NULL));
    return _lin_ret;
}

void * lin_mutex_val_ptr(lin_T_RtMutex * v_mPtr) {
    void * _lin_ret = (v_mPtr)->f_val;
    return _lin_ret;
}

void lin_mutex_lock(lin_T_RtMutex * v_mPtr) {
    lin_plat_mutex_lock((v_mPtr)->f_osLock);
}

void lin_mutex_unlock(lin_T_RtMutex * v_mPtr) {
    lin_plat_mutex_unlock((v_mPtr)->f_osLock);
}

lin_T_RtChannel * lin_chan_new_traced(size_t v_elemSizeIn, int64_t v_capIn, int v_elemKind, lin_T_RtTypeDesc * v_elemDesc) {
    int64_t _lin_b1 = {0};
    if ((v_capIn <= ((int64_t)0))) {
        _lin_b1 = ((int64_t)1);
    } else {
        _lin_b1 = v_capIn;
    }
    int64_t v_cap = _lin_b1;
    size_t _lin_b2 = {0};
    if ((((int64_t)(v_elemSizeIn)) <= ((int64_t)0))) {
        _lin_b2 = ((size_t)(((int64_t)1)));
    } else {
        _lin_b2 = v_elemSizeIn;
    }
    size_t v_esz = _lin_b2;
    lin_T_RtChannel * _lin_b3 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtChannel * v_chPtr = ((lin_T_RtChannel *)(lin_fn_GcAllocRaw((&(lin_g_gChanDesc)), ((size_t)(((int64_t)sizeof(lin_T_RtChannel)))))));
        uint8_t * v_buf = ((uint8_t *)(lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)((((int64_t)(v_esz)) * v_cap))))));
        void * v_osSync = lin_plat_chan_create();
        (*(v_chPtr)) = ((lin_T_RtChannel){ .f_buf = v_buf, .f_cap = v_cap, .f_head = ((int64_t)0), .f_count = ((int64_t)0), .f_elemSize = v_esz, .f_elemKind = v_elemKind, .f_elemDesc = v_elemDesc, .f_closed = false, .f_osSync = v_osSync, .f_waiters = ((lin_T_RtChanWaitNode *)NULL) });
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        _lin_b3 = v_chPtr;
    }
    lin_T_RtChannel * _lin_ret = _lin_b3;
    return _lin_ret;
}

bool lin_chan_send_res(lin_T_RtChannel * v_chPtr, void * v_val) {
    bool _lin_b1 = {0};
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        while (((!((v_chPtr)->f_closed)) && ((v_chPtr)->f_count >= (v_chPtr)->f_cap))) {
            lin_plat_chan_wait_not_full(v_osSync);
        }
        lin_T_RtChannel v_ch = (*(v_chPtr));
        if ((v_ch).f_closed) {
            lin_plat_chan_unlock(v_osSync);
            bool _lin_ret = false;
            return _lin_ret;
        }
        int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
        int64_t v_tail = ((((v_ch).f_head + (v_ch).f_count)) % ((v_ch).f_cap));
        memcpy(((void *)((((v_ch).f_buf) + ((v_esz * v_tail))))), v_val, (v_ch).f_elemSize);
        (v_ch).f_count += ((int64_t)1);
        (*(v_chPtr)) = v_ch;
        lin_plat_chan_signal_not_empty(v_osSync);
        lin_fn_NotifyChanWaiters(v_chPtr);
        lin_plat_chan_unlock(v_osSync);
        _lin_b1 = true;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

int lin_chan_try_send(lin_T_RtChannel * v_chPtr, void * v_val) {
    int _lin_b1 = {0};
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        lin_T_RtChannel v_ch = (*(v_chPtr));
        if ((v_ch).f_closed) {
            lin_plat_chan_unlock(v_osSync);
            int _lin_ret = ((int)(((int64_t)2)));
            return _lin_ret;
        }
        if (((v_ch).f_count >= (v_ch).f_cap)) {
            lin_plat_chan_unlock(v_osSync);
            int _lin_ret = ((int)(((int64_t)1)));
            return _lin_ret;
        }
        int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
        int64_t v_tail = ((((v_ch).f_head + (v_ch).f_count)) % ((v_ch).f_cap));
        memcpy(((void *)((((v_ch).f_buf) + ((v_esz * v_tail))))), v_val, (v_ch).f_elemSize);
        (v_ch).f_count += ((int64_t)1);
        (*(v_chPtr)) = v_ch;
        lin_plat_chan_signal_not_empty(v_osSync);
        lin_fn_NotifyChanWaiters(v_chPtr);
        lin_plat_chan_unlock(v_osSync);
        _lin_b1 = ((int)(((int64_t)0)));
    }
    int _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_chan_recv(lin_T_RtChannel * v_chPtr, void * v_outVal) {
    bool _lin_b1 = {0};
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        while ((((v_chPtr)->f_count == ((int64_t)0)) && (!((v_chPtr)->f_closed)))) {
            lin_plat_chan_wait_not_empty(v_osSync);
        }
        lin_T_RtChannel v_ch = (*(v_chPtr));
        if (((v_ch).f_count == ((int64_t)0))) {
            memset(v_outVal, ((int)(((int64_t)0))), (v_ch).f_elemSize);
            lin_plat_chan_unlock(v_osSync);
            bool _lin_ret = false;
            return _lin_ret;
        }
        int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
        memcpy(v_outVal, ((void *)((((v_ch).f_buf) + ((v_esz * (v_ch).f_head))))), (v_ch).f_elemSize);
        (v_ch).f_head = ((((v_ch).f_head + ((int64_t)1))) % ((v_ch).f_cap));
        (v_ch).f_count -= ((int64_t)1);
        (*(v_chPtr)) = v_ch;
        lin_plat_chan_signal_not_full(v_osSync);
        lin_fn_NotifyChanWaiters(v_chPtr);
        lin_plat_chan_unlock(v_osSync);
        _lin_b1 = true;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

int lin_chan_try_recv(lin_T_RtChannel * v_chPtr, void * v_outVal) {
    int _lin_b1 = {0};
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        lin_T_RtChannel v_ch = (*(v_chPtr));
        if (((v_ch).f_count == ((int64_t)0))) {
            memset(v_outVal, ((int)(((int64_t)0))), (v_ch).f_elemSize);
            bool v_isCl = (v_ch).f_closed;
            lin_plat_chan_unlock(v_osSync);
            int _lin_b2 = {0};
            if (v_isCl) {
                _lin_b2 = ((int)(((int64_t)2)));
            } else {
                _lin_b2 = ((int)(((int64_t)1)));
            }
            int _lin_ret = _lin_b2;
            return _lin_ret;
        }
        int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
        memcpy(v_outVal, ((void *)((((v_ch).f_buf) + ((v_esz * (v_ch).f_head))))), (v_ch).f_elemSize);
        (v_ch).f_head = ((((v_ch).f_head + ((int64_t)1))) % ((v_ch).f_cap));
        (v_ch).f_count -= ((int64_t)1);
        (*(v_chPtr)) = v_ch;
        lin_plat_chan_signal_not_full(v_osSync);
        lin_fn_NotifyChanWaiters(v_chPtr);
        lin_plat_chan_unlock(v_osSync);
        _lin_b1 = ((int)(((int64_t)0)));
    }
    int _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_chan_close(lin_T_RtChannel * v_chPtr) {
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        if ((!((v_chPtr)->f_closed))) {
            (v_chPtr)->f_closed = true;
            lin_plat_chan_broadcast_all(v_osSync);
            lin_fn_NotifyChanWaiters(v_chPtr);
        }
        lin_plat_chan_unlock(v_osSync);
    }
}

int64_t lin_chan_len(lin_T_RtChannel * v_chPtr) {
    int64_t _lin_b1 = {0};
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        int64_t v_n = (v_chPtr)->f_count;
        lin_plat_chan_unlock(v_osSync);
        _lin_b1 = v_n;
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

int64_t lin_chan_cap(lin_T_RtChannel * v_chPtr) {
    int64_t _lin_b1 = {0};
    {
        _lin_b1 = (v_chPtr)->f_cap;
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

bool lin_chan_is_closed(lin_T_RtChannel * v_chPtr) {
    bool _lin_b1 = {0};
    {
        void * v_osSync = (v_chPtr)->f_osSync;
        lin_plat_chan_lock(v_osSync);
        bool v_c = (v_chPtr)->f_closed;
        lin_plat_chan_unlock(v_osSync);
        _lin_b1 = v_c;
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

int64_t lin_chan_select(lin_T_RtSelectCase * v_casesPtr, int64_t v_count, bool v_hasDefault, bool * v_outOk) {
    int64_t _lin_b1 = {0};
    {
        if (((v_count <= ((int64_t)0)) || ((v_casesPtr) == NULL))) {
            if ((!(((v_outOk) == NULL)))) {
                (*(v_outOk)) = false;
            }
            if (v_hasDefault) {
                int64_t _lin_ret = (-((int64_t)1));
                return _lin_ret;
            }
            lin_T_RtSelectSignal * v_sig = lin_fn_EnsureSelectSignal();
            lin_plat_mutex_lock((v_sig)->f_lock);
            (v_sig)->f_notified = false;
            while ((!((v_sig)->f_notified))) {
                lin_plat_cond_wait((v_sig)->f_cond, (v_sig)->f_lock);
            }
            lin_plat_mutex_unlock((v_sig)->f_lock);
            int64_t _lin_ret = (-((int64_t)1));
            return _lin_ret;
        }
        if ((v_count <= ((int64_t)64))) {
            lin_Arr_RawPtr__RtChannel_64 v_uniqBuf = ((lin_Arr_RawPtr__RtChannel_64){0});
            lin_Arr_RtChanWaitNode_64 v_waitBuf = ((lin_Arr_RtChanWaitNode_64){0});
            int64_t _lin_ret = lin_fn_SelectRunWithBufs(v_casesPtr, v_count, v_hasDefault, v_outOk, ((lin_T_RtChannel * *)((v_uniqBuf).data)), ((lin_T_RtChanWaitNode *)((v_waitBuf).data)));
            return _lin_ret;
        }
        lin_T_RtChannel * * v_uniqHeap = ((lin_T_RtChannel * *)(calloc(((size_t)(v_count)), ((size_t)(((int64_t)sizeof(lin_T_RtChannel *)))))));
        lin_T_RtChanWaitNode * v_waitHeap = ((lin_T_RtChanWaitNode *)(calloc(((size_t)(v_count)), ((size_t)(((int64_t)sizeof(lin_T_RtChanWaitNode)))))));
        int64_t v_res = lin_fn_SelectRunWithBufs(v_casesPtr, v_count, v_hasDefault, v_outOk, v_uniqHeap, v_waitHeap);
        free(((void *)(v_uniqHeap)));
        free(((void *)(v_waitHeap)));
        _lin_b1 = v_res;
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_rt_task_run_and_cleanup(void * v_rawTask) {
    {
        lin_T_RtTask * v_tPtr = ((lin_T_RtTask *)(v_rawTask));
        lin_gc_top_frame = ((lin_T_RtGcRootFrame *)NULL);
        lin_fn_DeferResetThread();
        lin_g_gGcInhibit = ((int)(((int64_t)0)));
        lin_T_RtString v_errMsg = lin_fn_RtStrLit(((char *)NULL), ((int64_t)0));
        bool v_ok = lin_recover_run(((lin_CF_CFunc_Fn_RawPtr__CVoid__Unit)lin_fn_LinTaskRecoverTramp), v_rawTask, (&(v_errMsg)));
        if ((!(v_ok))) {
            (v_tPtr)->f_panicked = true;
            (v_tPtr)->f_panicMsg = v_errMsg;
        }
        lin_fn_DeferCleanupThread();
        lin_plat_gc_lock();
        lin_g_gActiveThreads -= ((int)(((int64_t)1)));
        lin_plat_gc_unlock();
    }
}

lin_T_RtTask * lin_task_spawn_traced(lin_CF_CFunc_Fn_RawPtr__CVoid_RawPtr__CVoid__Unit v_fn, void * v_env, size_t v_resSizeIn, int v_resKind, lin_T_RtTypeDesc * v_resDesc) {
    lin_T_RtTask * _lin_b1 = {0};
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtTask * v_tPtr = ((lin_T_RtTask *)(lin_fn_GcAllocRaw((&(lin_g_gTaskDesc)), ((size_t)(((int64_t)sizeof(lin_T_RtTask)))))));
        void * v_resPtr = ((void *)NULL);
        if ((((int64_t)(v_resSizeIn)) > ((int64_t)0))) {
            v_resPtr = lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), v_resSizeIn);
        }
        (*(v_tPtr)) = ((lin_T_RtTask){ .f_fn = v_fn, .f_env = v_env, .f_res = v_resPtr, .f_resSize = v_resSizeIn, .f_resKind = v_resKind, .f_resDesc = v_resDesc, .f_panicked = false, .f_panicMsg = lin_fn_RtStrLit(((char *)NULL), ((int64_t)0)), .f_joined = false, .f_osThread = ((void *)NULL) });
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
        lin_plat_gc_lock();
        lin_g_gActiveThreads += ((int)(((int64_t)1)));
        lin_plat_gc_unlock();
        void * v_handle = lin_plat_thread_spawn(((void *)(v_tPtr)));
        if (((v_handle) == NULL)) {
            lin_plat_gc_lock();
            lin_g_gActiveThreads -= ((int)(((int64_t)1)));
            lin_plat_gc_unlock();
            char * v_msg = ((char *)"lin runtime: thread spawn failed\n");
            lin_plat_write_stderr(v_msg, ((int64_t)(strlen(v_msg))), false);
            exit(((int)(((int64_t)1))));
        }
        (v_tPtr)->f_osThread = v_handle;
        _lin_b1 = v_tPtr;
    }
    lin_T_RtTask * _lin_ret = _lin_b1;
    return _lin_ret;
}

void lin_task_join_val(lin_T_RtTask * v_tPtr, void * v_outRes) {
    if (((v_tPtr) == NULL)) {
        return;
    }
    {
        if ((!((v_tPtr)->f_joined))) {
            void * v_handle = (v_tPtr)->f_osThread;
            (v_tPtr)->f_joined = true;
            (v_tPtr)->f_osThread = ((void *)NULL);
            lin_plat_thread_join(v_handle);
        }
        lin_T_RtTask v_t = (*(v_tPtr));
        if ((v_t).f_panicked) {
            lin_panic((v_t).f_panicMsg);
        }
        if ((((!(((v_outRes) == NULL))) && (!((((v_t).f_res) == NULL)))) && (((int64_t)((v_t).f_resSize)) > ((int64_t)0)))) {
            memcpy(v_outRes, (v_t).f_res, (v_t).f_resSize);
        }
    }
}

static void lin_fn_GcMarkPtr(void * v_payload) {
    {
        if (((v_payload) == NULL)) {
            return;
        }
        lin_T_RtGcHeader * v_hdrPtr = ((((lin_T_RtGcHeader *)(v_payload))) - (((int64_t)1)));
        lin_T_RtGcHeader v_hdr = (*(v_hdrPtr));
        if (((v_hdr).f_marked != ((uint8_t)(((int64_t)0))))) {
            return;
        }
        (v_hdr).f_marked = ((uint8_t)(((int64_t)1)));
        (*(v_hdrPtr)) = v_hdr;
        if ((((v_hdr).f_desc) == NULL)) {
            return;
        }
        lin_T_RtTypeDesc v_d = (*((v_hdr).f_desc));
        if ((!((((v_d).f_trace) == NULL)))) {
            ((v_d).f_trace)(v_payload);
        }
        uint8_t * v_base = ((uint8_t *)(v_payload));
        int64_t v_i = ((int64_t)0);
        int64_t v_pcnt = ((int64_t)((v_d).f_ptrCount));
        while ((v_i < v_pcnt)) {
            int64_t v_off = ((int64_t)((((v_d).f_ptrOffsets)[v_i])));
            void * v_child = ((void *)NULL);
            memcpy(((void *)((&(v_child)))), ((void *)(((v_base) + (v_off)))), ((size_t)(((int64_t)sizeof(void *)))));
            lin_fn_GcMarkPtr(v_child);
            v_i += ((int64_t)1);
        }
    }
}

static void lin_fn_GcMarkElem(uint8_t * v_elem, int v_kind, lin_T_RtTypeDesc * v_desc) {
    {
        if ((v_kind == lin_c_ELEM_PTR)) {
            void * v_child = ((void *)NULL);
            memcpy(((void *)((&(v_child)))), ((void *)(v_elem)), ((size_t)(((int64_t)sizeof(void *)))));
            lin_fn_GcMarkPtr(v_child);
        } else {
            if ((v_kind == lin_c_ELEM_STR)) {
                lin_T_RtString v_s = ((lin_T_RtString){ .f_data = ((char *)NULL), .f_len = ((int64_t)0), .f_heap = ((uint8_t)0) });
                memcpy(((void *)((&(v_s)))), ((void *)(v_elem)), ((size_t)(((int64_t)sizeof(lin_T_RtString)))));
                lin_gc_mark_str(v_s);
            } else {
                if (((v_kind == lin_c_ELEM_STRUCT) && (!(((v_desc) == NULL))))) {
                    lin_T_RtTypeDesc v_d = (*(v_desc));
                    if ((!((((v_d).f_trace) == NULL)))) {
                        ((v_d).f_trace)(((void *)(v_elem)));
                    }
                    int64_t v_i = ((int64_t)0);
                    int64_t v_pcnt = ((int64_t)((v_d).f_ptrCount));
                    while ((v_i < v_pcnt)) {
                        int64_t v_off = ((int64_t)((((v_d).f_ptrOffsets)[v_i])));
                        void * v_child = ((void *)NULL);
                        memcpy(((void *)((&(v_child)))), ((void *)(((v_elem) + (v_off)))), ((size_t)(((int64_t)sizeof(void *)))));
                        lin_fn_GcMarkPtr(v_child);
                        v_i += ((int64_t)1);
                    }
                }
            }
        }
    }
}

static void * lin_fn_GcAllocRaw(lin_T_RtTypeDesc * v_desc, size_t v_payloadSize) {
    void * _lin_b1 = {0};
    {
        bool v_needLock = (((int64_t)(lin_g_gActiveThreads)) != ((int64_t)0));
        if (v_needLock) {
            lin_plat_gc_lock();
        }
        int64_t v_psz = ((int64_t)(v_payloadSize));
        if (((((((int64_t)(lin_g_gGcLiveBytes)) + v_psz) >= ((int64_t)(lin_g_gGcThreshold))) && (((int64_t)(lin_g_gActiveThreads)) == ((int64_t)0))) && (((int64_t)(lin_g_gGcInhibit)) == ((int64_t)0)))) {
            lin_fn_GcCollectLocked();
        }
        size_t v_total = ((size_t)((((int64_t)sizeof(lin_T_RtGcHeader)) + v_psz)));
        lin_T_RtGcHeader * v_hdrPtr = ((lin_T_RtGcHeader *)(calloc(((size_t)(((int64_t)1))), v_total)));
        if (((v_hdrPtr) == NULL)) {
            if (v_needLock) {
                lin_plat_gc_unlock();
            }
            char * v_msg = ((char *)"lin runtime: out of memory\n");
            lin_plat_write_stderr(v_msg, ((int64_t)(strlen(v_msg))), false);
            abort();
        }
        (*(v_hdrPtr)) = ((lin_T_RtGcHeader){ .f_next = lin_g_gGcHead, .f_desc = v_desc, .f_marked = ((uint8_t)(((int64_t)0))) });
        lin_g_gGcHead = v_hdrPtr;
        lin_g_gGcLiveBytes = ((size_t)((((int64_t)(lin_g_gGcLiveBytes)) + v_psz)));
        lin_g_gGcLiveCount = ((size_t)((((int64_t)(lin_g_gGcLiveCount)) + ((int64_t)1))));
        if (v_needLock) {
            lin_plat_gc_unlock();
        }
        _lin_b1 = ((void *)(((v_hdrPtr) + (((int64_t)1)))));
    }
    void * _lin_ret = _lin_b1;
    return _lin_ret;
}

static lin_T_RtString lin_fn_RtStrLit(char * v_p, int64_t v_len) {
    lin_T_RtString _lin_ret = ((lin_T_RtString){ .f_data = v_p, .f_len = v_len, .f_heap = ((uint8_t)0) });
    return _lin_ret;
}

static void lin_fn_MapAllocBuckets(lin_T_RtMap * v_mPtr, int64_t v_cap) {
    {
        (v_mPtr)->f_cap = v_cap;
        (v_mPtr)->f_states = ((uint8_t *)(lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)(v_cap)))));
        (v_mPtr)->f_keys = ((uint8_t *)(lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)((((int64_t)((v_mPtr)->f_keySize)) * v_cap))))));
        if ((((int64_t)((v_mPtr)->f_valSize)) > ((int64_t)0))) {
            (v_mPtr)->f_vals = ((uint8_t *)(lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)((((int64_t)((v_mPtr)->f_valSize)) * v_cap))))));
        } else {
            (v_mPtr)->f_vals = ((uint8_t *)NULL);
        }
    }
}

static void lin_fn_MapRehash(lin_T_RtMap * v_mPtr, int64_t v_newCap) {
    {
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        lin_T_RtMap v_m = (*(v_mPtr));
        uint8_t * v_oldStates = (v_m).f_states;
        uint8_t * v_oldKeys = (v_m).f_keys;
        uint8_t * v_oldVals = (v_m).f_vals;
        int64_t v_oldCap = (v_m).f_cap;
        int64_t v_ksz = ((int64_t)((v_m).f_keySize));
        int64_t v_vsz = ((int64_t)((v_m).f_valSize));
        lin_fn_MapAllocBuckets(v_mPtr, v_newCap);
        v_m = (*(v_mPtr));
        (v_m).f_len = ((int64_t)0);
        (*(v_mPtr)) = v_m;
        int64_t v_i = ((int64_t)0);
        while ((v_i < v_oldCap)) {
            if ((((v_oldStates)[v_i]) == ((uint8_t)(((int64_t)1))))) {
                void * v_k = ((void *)(((v_oldKeys) + ((v_ksz * v_i)))));
                void * _lin_b1 = {0};
                if ((v_vsz > ((int64_t)0))) {
                    _lin_b1 = ((void *)(((v_oldVals) + ((v_vsz * v_i)))));
                } else {
                    _lin_b1 = ((void *)NULL);
                }
                void * v_v = _lin_b1;
                lin_map_set(v_mPtr, v_k, v_v);
            }
            v_i += ((int64_t)1);
        }
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
    }
}

static int64_t lin_fn_MapFind(lin_T_RtMap * v_mPtr, void * v_key) {
    int64_t _lin_b1 = {0};
    {
        lin_T_RtMap v_m = (*(v_mPtr));
        uint64_t v_mask = ((uint64_t)(((v_m).f_cap - ((int64_t)1))));
        uint64_t v_idx = (((v_m).f_hash)(v_key) & v_mask);
        int64_t v_ksz = ((int64_t)((v_m).f_keySize));
        int64_t v_step = ((int64_t)0);
        while ((v_step < (v_m).f_cap)) {
            int64_t v_slot = ((int64_t)(((v_idx + ((uint64_t)(v_step))) & v_mask)));
            uint8_t v_st = (((v_m).f_states)[v_slot]);
            if ((v_st == ((uint8_t)(((int64_t)0))))) {
                int64_t _lin_ret = (-((int64_t)1));
                return _lin_ret;
            }
            if (((v_st == ((uint8_t)(((int64_t)1)))) && ((v_m).f_eq)(((void *)((((v_m).f_keys) + ((v_ksz * v_slot))))), v_key))) {
                int64_t _lin_ret = v_slot;
                return _lin_ret;
            }
            v_step += ((int64_t)1);
        }
        _lin_b1 = (-((int64_t)1));
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

static void lin_fn_GcCollectLocked(void) {
    {
        lin_T_RtGcRootFrame * v_fPtr = lin_gc_top_frame;
        while ((!(((v_fPtr) == NULL)))) {
            lin_T_RtGcRootFrame v_f = (*(v_fPtr));
            if (((!((((v_f).f_tracedFn) == NULL))) && (!((((v_f).f_tracedAddr) == NULL))))) {
                ((v_f).f_tracedFn)((v_f).f_tracedAddr);
            }
            int64_t v_i = ((int64_t)0);
            int64_t v_cnt = ((int64_t)((v_f).f_count));
            while ((v_i < v_cnt)) {
                void * * v_slotPtr = (((v_f).f_slots)[v_i]);
                if ((!(((v_slotPtr) == NULL)))) {
                    lin_fn_GcMarkPtr((*(v_slotPtr)));
                }
                v_i += ((int64_t)1);
            }
            v_fPtr = (v_f).f_prev;
        }
        lin_fn_DeferMarkGcEntries();
        lin_T_RtGcHeader * v_prev = ((lin_T_RtGcHeader *)NULL);
        lin_T_RtGcHeader * v_cur = lin_g_gGcHead;
        int64_t v_keptBytes = ((int64_t)0);
        int64_t v_keptCount = ((int64_t)0);
        while ((!(((v_cur) == NULL)))) {
            lin_T_RtGcHeader v_hdr = (*(v_cur));
            lin_T_RtGcHeader * v_nxt = (v_hdr).f_next;
            if (((v_hdr).f_marked == ((uint8_t)(((int64_t)0))))) {
                if (((v_prev) == NULL)) {
                    lin_g_gGcHead = v_nxt;
                } else {
                    (v_prev)->f_next = v_nxt;
                }
                free(((void *)(v_cur)));
            } else {
                (v_cur)->f_marked = ((uint8_t)(((int64_t)0)));
                if ((!((((v_hdr).f_desc) == NULL)))) {
                    v_keptBytes += ((int64_t)(((v_hdr).f_desc)->f_size));
                }
                v_keptCount += ((int64_t)1);
                v_prev = v_cur;
            }
            v_cur = v_nxt;
        }
        lin_g_gGcLiveBytes = ((size_t)(v_keptBytes));
        lin_g_gGcLiveCount = ((size_t)(v_keptCount));
        int64_t v_nextThreshold = (v_keptBytes * ((int64_t)2));
        if ((v_nextThreshold < (((int64_t)512) * ((int64_t)1024)))) {
            v_nextThreshold = (((int64_t)512) * ((int64_t)1024));
        }
        lin_g_gGcThreshold = ((size_t)(v_nextThreshold));
    }
}

static void lin_fn_DeferCleanupThread(void) {
    {
        uint8_t * v_inlinePtr = ((uint8_t *)((lin_g_gDeferInline).data));
        if (((!(((lin_g_gDeferBuf) == NULL))) && (((int64_t)(uintptr_t)(lin_g_gDeferBuf)) != ((int64_t)(uintptr_t)(v_inlinePtr))))) {
            free(((void *)(lin_g_gDeferBuf)));
        }
        lin_fn_DeferResetThread();
    }
}

static void lin_fn_TestFailCstr(char * v_msg) {
    lin_test_fail(lin_fn_RtStrLit(v_msg, ((int64_t)(strlen(v_msg)))));
}

static bool lin_fn_RtStrEq(lin_T_RtString v_a, lin_T_RtString v_b) {
    if (((v_a).f_len != (v_b).f_len)) {
        bool _lin_ret = false;
        return _lin_ret;
    }
    if ((((v_a).f_len == ((int64_t)0)) || (((int64_t)(uintptr_t)((v_a).f_data)) == ((int64_t)(uintptr_t)((v_b).f_data))))) {
        bool _lin_ret = true;
        return _lin_ret;
    }
    bool _lin_b1 = {0};
    {
        if (((v_a).f_len <= ((int64_t)32))) {
            uint8_t * v_pa = ((uint8_t *)((v_a).f_data));
            uint8_t * v_pb = ((uint8_t *)((v_b).f_data));
            int64_t v_i = ((int64_t)0);
            while ((v_i < (v_a).f_len)) {
                if ((((v_pa)[v_i]) != ((v_pb)[v_i]))) {
                    bool _lin_ret = false;
                    return _lin_ret;
                }
                v_i += ((int64_t)1);
            }
            bool _lin_ret = true;
            return _lin_ret;
        }
        _lin_b1 = (memcmp(((void *)((v_a).f_data)), ((void *)((v_b).f_data)), ((size_t)((v_a).f_len))) == ((int)0));
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

static char * lin_fn_GcAllocRawBytes(int64_t v_sz) {
    char * _lin_ret = ((char *)(lin_fn_GcAllocRaw((&(lin_g_gRawBytesDesc)), ((size_t)(v_sz)))));
    return _lin_ret;
}

static lin_T_RtString lin_fn_RtStrHeap(char * v_p, int64_t v_len) {
    lin_T_RtString _lin_ret = ((lin_T_RtString){ .f_data = v_p, .f_len = v_len, .f_heap = ((uint8_t)1) });
    return _lin_ret;
}

static void lin_fn_UnixInitGcMutex(void) {
    {
        pthread_mutex_init(((void *)(((uint64_t *)((lin_g_gUnixGcMutex).data)))), ((void *)NULL));
    }
}

static void lin_fn_UnixWriteFdRaw(int v_fd, char * v_data, int64_t v_len, bool v_nl) {
    {
        fflush(((void *)NULL));
        if (((!(((v_data) == NULL))) && (v_len > ((int64_t)0)))) {
            int64_t v_off = ((int64_t)0);
            while ((v_off < v_len)) {
                int64_t v_n = write(v_fd, ((void *)(((v_data) + (v_off)))), ((size_t)((v_len - v_off))));
                if ((v_n <= ((int64_t)0))) {
                    break;
                }
                v_off += v_n;
            }
        }
        if (v_nl) {
            uint8_t v_nlByte = ((uint8_t)(((int64_t)10)));
            write(v_fd, ((void *)((&(v_nlByte)))), ((size_t)(((int64_t)1))));
        }
    }
}

static bool lin_fn_PlatReadStdinByte(uint8_t * v_outByte) {
    bool _lin_b1 = {0};
    {
        int64_t v_got = read(((int)(((int64_t)0))), ((void *)(v_outByte)), ((size_t)(((int64_t)1))));
        _lin_b1 = (v_got == ((int64_t)1));
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

static int64_t lin_fn_PlatReadStdinExact(uint8_t * v_buf, int64_t v_n) {
    int64_t _lin_b1 = {0};
    {
        int64_t v_off = ((int64_t)0);
        while ((v_off < v_n)) {
            int64_t v_got = read(((int)(((int64_t)0))), ((void *)(((v_buf) + (v_off)))), ((size_t)((v_n - v_off))));
            if ((v_got <= ((int64_t)0))) {
                break;
            }
            v_off += v_got;
        }
        _lin_b1 = v_off;
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

static void lin_fn_PlatInitConsoleUtf8(void) {
}

static void lin_fn_ListPushRtString(lin_T_RtList * v_lPtr, lin_T_RtString v_s) {
    {
        lin_T_RtList v_l = (*(v_lPtr));
        lin_list_ensure(v_lPtr, ((v_l).f_len + ((int64_t)1)));
        v_l = (*(v_lPtr));
        lin_T_RtString * v_slot = ((((lin_T_RtString *)((v_l).f_data))) + ((v_l).f_len));
        (*(v_slot)) = v_s;
        (v_l).f_len += ((int64_t)1);
        (*(v_lPtr)) = v_l;
    }
}

static int64_t lin_fn_UnixDirentNameOff(void) {
    int64_t _lin_ret = ((int64_t)19);
    return _lin_ret;
}

static bool lin_fn_IsDotOrDotDot(char * v_name) {
    bool _lin_b1 = {0};
    {
        uint8_t v_c0 = ((uint8_t)(((v_name)[((int64_t)0)])));
        if ((v_c0 != ((uint8_t)46u))) {
            bool _lin_ret = false;
            return _lin_ret;
        }
        uint8_t v_c1 = ((uint8_t)(((v_name)[((int64_t)1)])));
        if ((v_c1 == ((uint8_t)(((int64_t)0))))) {
            bool _lin_ret = true;
            return _lin_ret;
        }
        _lin_b1 = ((v_c1 == ((uint8_t)46u)) && (((uint8_t)(((v_name)[((int64_t)2)]))) == ((uint8_t)(((int64_t)0)))));
    }
    bool _lin_ret = _lin_b1;
    return _lin_ret;
}

static void lin_fn_PlatSortRtStrings(lin_T_RtString * v_arr, int64_t v_count) {
    if ((v_count <= ((int64_t)1))) {
        return;
    }
    {
        int64_t v_gap = ((v_count) / (((int64_t)2)));
        while ((v_gap > ((int64_t)0))) {
            int64_t v_i = v_gap;
            while ((v_i < v_count)) {
                lin_T_RtString v_tmp = (*(((v_arr) + (v_i))));
                int64_t v_j = v_i;
                while (((v_j >= v_gap) && (lin_fn_PlatCmpRtStr((*(((v_arr) + ((v_j - v_gap))))), v_tmp) > ((int)(((int64_t)0)))))) {
                    (*(((v_arr) + (v_j)))) = (*(((v_arr) + ((v_j - v_gap)))));
                    v_j -= v_gap;
                }
                (*(((v_arr) + (v_j)))) = v_tmp;
                v_i += ((int64_t)1);
            }
            v_gap /= ((int64_t)2);
        }
    }
}

static void lin_fn_PlatMkdirSingle(char * v_path) {
    {
        mkdir(v_path, ((uint32_t)(((int64_t)0x1ED))));
    }
}

static void * lin_fn_UnixThreadEntry(void * v_arg) {
    lin_rt_task_run_and_cleanup(v_arg);
    void * _lin_ret = ((void *)NULL);
    return _lin_ret;
}

static void lin_fn_SbGrow(lin_T_RtStringBuilder * v_sbPtr, int64_t v_extra) {
    {
        lin_T_RtStringBuilder v_sb = (*(v_sbPtr));
        if (((((v_sb).f_len + v_extra) + ((int64_t)1)) <= (v_sb).f_cap)) {
            return;
        }
        lin_g_gGcInhibit += ((int)(((int64_t)1)));
        int64_t v_ncap = ((v_sb).f_cap * ((int64_t)2));
        while ((v_ncap < (((v_sb).f_len + v_extra) + ((int64_t)1)))) {
            v_ncap *= ((int64_t)2);
        }
        char * v_nbuf = lin_fn_GcAllocRawBytes(v_ncap);
        if (((v_sb).f_len > ((int64_t)0))) {
            memcpy(((void *)(v_nbuf)), ((void *)((v_sb).f_data)), ((size_t)((v_sb).f_len)));
        }
        (v_sb).f_data = v_nbuf;
        (v_sb).f_cap = v_ncap;
        (*(v_sbPtr)) = v_sb;
        lin_g_gGcInhibit -= ((int)(((int64_t)1)));
    }
}

static void lin_fn_SbAppendCstrLen(lin_T_RtStringBuilder * v_sbPtr, char * v_p, int64_t v_len) {
    if ((v_len <= ((int64_t)0))) {
        return;
    }
    {
        lin_fn_SbGrow(v_sbPtr, v_len);
        lin_T_RtStringBuilder v_sb = (*(v_sbPtr));
        memcpy(((void *)((((v_sb).f_data) + ((v_sb).f_len)))), ((void *)(v_p)), ((size_t)(v_len)));
        (v_sb).f_len += v_len;
        (*(v_sbPtr)) = v_sb;
    }
}

static void lin_fn_NotifyChanWaiters(lin_T_RtChannel * v_chPtr) {
    {
        lin_T_RtChanWaitNode * v_w = (v_chPtr)->f_waiters;
        while ((!(((v_w) == NULL)))) {
            lin_T_RtSelectSignal * v_sig = (v_w)->f_sig;
            if ((!(((v_sig) == NULL)))) {
                lin_plat_mutex_lock((v_sig)->f_lock);
                (v_sig)->f_notified = true;
                lin_plat_cond_signal((v_sig)->f_cond);
                lin_plat_mutex_unlock((v_sig)->f_lock);
            }
            v_w = (v_w)->f_next;
        }
    }
}

static lin_T_RtSelectSignal * lin_fn_EnsureSelectSignal(void) {
    lin_T_RtSelectSignal * _lin_b1 = {0};
    {
        lin_T_RtSelectSignal * v_sig = (&(lin_g_gSelectSignal));
        if ((!((v_sig)->f_inited))) {
            (v_sig)->f_lock = lin_plat_mutex_create();
            (v_sig)->f_cond = lin_plat_cond_create();
            (v_sig)->f_notified = false;
            (v_sig)->f_inited = true;
        }
        _lin_b1 = v_sig;
    }
    lin_T_RtSelectSignal * _lin_ret = _lin_b1;
    return _lin_ret;
}

static int64_t lin_fn_SelectRunWithBufs(lin_T_RtSelectCase * v_casesPtr, int64_t v_count, bool v_hasDefault, bool * v_outOk, lin_T_RtChannel * * v_uniqChans, lin_T_RtChanWaitNode * v_waitNodes) {
    int64_t _lin_b1 = {0};
    {
        int64_t v_uniqCount = ((int64_t)0);
        int64_t v_ci = ((int64_t)0);
        while ((v_ci < v_count)) {
            lin_T_RtSelectCase v_c = ((v_casesPtr)[v_ci]);
            if ((((v_c).f_kind != ((int)(((int64_t)0)))) && (!((((v_c).f_ch) == NULL))))) {
                bool v_seen = false;
                int64_t v_ui = ((int64_t)0);
                while ((v_ui < v_uniqCount)) {
                    if ((((int64_t)(uintptr_t)(((v_uniqChans)[v_ui]))) == ((int64_t)(uintptr_t)((v_c).f_ch)))) {
                        v_seen = true;
                        break;
                    }
                    v_ui += ((int64_t)1);
                }
                if ((!(v_seen))) {
                    ((v_uniqChans)[v_uniqCount]) = (v_c).f_ch;
                    v_uniqCount += ((int64_t)1);
                }
            }
            v_ci += ((int64_t)1);
        }
        if ((v_uniqCount == ((int64_t)0))) {
            if ((!(((v_outOk) == NULL)))) {
                (*(v_outOk)) = false;
            }
            if (v_hasDefault) {
                int64_t _lin_ret = (-((int64_t)1));
                return _lin_ret;
            }
            lin_T_RtSelectSignal * v_sig = lin_fn_EnsureSelectSignal();
            lin_plat_mutex_lock((v_sig)->f_lock);
            (v_sig)->f_notified = false;
            while ((!((v_sig)->f_notified))) {
                lin_plat_cond_wait((v_sig)->f_cond, (v_sig)->f_lock);
            }
            lin_plat_mutex_unlock((v_sig)->f_lock);
            int64_t _lin_ret = (-((int64_t)1));
            return _lin_ret;
        }
        int64_t v_si = ((int64_t)1);
        while ((v_si < v_uniqCount)) {
            lin_T_RtChannel * v_key = ((v_uniqChans)[v_si]);
            int64_t v_sj = (v_si - ((int64_t)1));
            while (((v_sj >= ((int64_t)0)) && (((int64_t)(uintptr_t)(((v_uniqChans)[v_sj]))) > ((int64_t)(uintptr_t)(v_key))))) {
                ((v_uniqChans)[(v_sj + ((int64_t)1))]) = ((v_uniqChans)[v_sj]);
                v_sj -= ((int64_t)1);
            }
            ((v_uniqChans)[(v_sj + ((int64_t)1))]) = v_key;
            v_si += ((int64_t)1);
        }
        lin_g_gSelectRng = ((lin_g_gSelectRng * ((uint64_t)6364136223846793005ULL)) + ((uint64_t)1442695040888963407ULL));
        int64_t v_startOff = ((((int64_t)(((lin_g_gSelectRng >> ((int64_t)16)) & ((uint64_t)0x7FFFFFFFFFFFFFFFULL))))) % (v_count));
        lin_T_RtSelectSignal * v_sig = lin_fn_EnsureSelectSignal();
        while (true) {
            int64_t v_li = ((int64_t)0);
            while ((v_li < v_uniqCount)) {
                lin_plat_chan_lock((((v_uniqChans)[v_li]))->f_osSync);
                v_li += ((int64_t)1);
            }
            int64_t v_k = ((int64_t)0);
            while ((v_k < v_count)) {
                int64_t v_idx = (((v_startOff + v_k)) % (v_count));
                lin_T_RtSelectCase v_c = ((v_casesPtr)[v_idx]);
                if ((((v_c).f_kind == ((int)(((int64_t)1)))) && (!((((v_c).f_ch) == NULL))))) {
                    lin_T_RtChannel v_ch = (*((v_c).f_ch));
                    if (((v_ch).f_count > ((int64_t)0))) {
                        int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
                        if (((!((((v_c).f_valPtr) == NULL))) && (v_esz > ((int64_t)0)))) {
                            memcpy((v_c).f_valPtr, ((void *)((((v_ch).f_buf) + ((v_esz * (v_ch).f_head))))), (v_ch).f_elemSize);
                        }
                        (v_ch).f_head = ((((v_ch).f_head + ((int64_t)1))) % ((v_ch).f_cap));
                        (v_ch).f_count -= ((int64_t)1);
                        (*((v_c).f_ch)) = v_ch;
                        lin_plat_chan_signal_not_full((v_ch).f_osSync);
                        lin_fn_NotifyChanWaiters((v_c).f_ch);
                        lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
                        if ((!(((v_outOk) == NULL)))) {
                            (*(v_outOk)) = true;
                        }
                        int64_t _lin_ret = v_idx;
                        return _lin_ret;
                    } else {
                        if ((v_ch).f_closed) {
                            if (((!((((v_c).f_valPtr) == NULL))) && (((int64_t)((v_ch).f_elemSize)) > ((int64_t)0)))) {
                                memset((v_c).f_valPtr, ((int)(((int64_t)0))), (v_ch).f_elemSize);
                            }
                            lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
                            if ((!(((v_outOk) == NULL)))) {
                                (*(v_outOk)) = false;
                            }
                            int64_t _lin_ret = v_idx;
                            return _lin_ret;
                        }
                    }
                } else {
                    if ((((v_c).f_kind == ((int)(((int64_t)2)))) && (!((((v_c).f_ch) == NULL))))) {
                        lin_T_RtChannel v_ch = (*((v_c).f_ch));
                        if ((v_ch).f_closed) {
                            lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
                            if ((!(((v_outOk) == NULL)))) {
                                (*(v_outOk)) = false;
                            }
                            int64_t _lin_ret = v_idx;
                            return _lin_ret;
                        } else {
                            if (((v_ch).f_count < (v_ch).f_cap)) {
                                int64_t v_esz = ((int64_t)((v_ch).f_elemSize));
                                int64_t v_tail = ((((v_ch).f_head + (v_ch).f_count)) % ((v_ch).f_cap));
                                if (((!((((v_c).f_valPtr) == NULL))) && (v_esz > ((int64_t)0)))) {
                                    memcpy(((void *)((((v_ch).f_buf) + ((v_esz * v_tail))))), (v_c).f_valPtr, (v_ch).f_elemSize);
                                }
                                (v_ch).f_count += ((int64_t)1);
                                (*((v_c).f_ch)) = v_ch;
                                lin_plat_chan_signal_not_empty((v_ch).f_osSync);
                                lin_fn_NotifyChanWaiters((v_c).f_ch);
                                lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
                                if ((!(((v_outOk) == NULL)))) {
                                    (*(v_outOk)) = true;
                                }
                                int64_t _lin_ret = v_idx;
                                return _lin_ret;
                            }
                        }
                    }
                }
                v_k += ((int64_t)1);
            }
            if (v_hasDefault) {
                lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
                if ((!(((v_outOk) == NULL)))) {
                    (*(v_outOk)) = false;
                }
                int64_t _lin_ret = (-((int64_t)1));
                return _lin_ret;
            }
            lin_plat_mutex_lock((v_sig)->f_lock);
            (v_sig)->f_notified = false;
            lin_plat_mutex_unlock((v_sig)->f_lock);
            int64_t v_wi = ((int64_t)0);
            while ((v_wi < v_uniqCount)) {
                ((v_waitNodes)[v_wi]) = ((lin_T_RtChanWaitNode){ .f_sig = v_sig, .f_next = (((v_uniqChans)[v_wi]))->f_waiters });
                (((v_uniqChans)[v_wi]))->f_waiters = (&(((v_waitNodes)[v_wi])));
                v_wi += ((int64_t)1);
            }
            lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
            lin_plat_mutex_lock((v_sig)->f_lock);
            while ((!((v_sig)->f_notified))) {
                lin_plat_cond_wait((v_sig)->f_cond, (v_sig)->f_lock);
            }
            lin_plat_mutex_unlock((v_sig)->f_lock);
            int64_t v_ri = ((int64_t)0);
            while ((v_ri < v_uniqCount)) {
                lin_plat_chan_lock((((v_uniqChans)[v_ri]))->f_osSync);
                lin_T_RtChanWaitNode * v_prev = ((lin_T_RtChanWaitNode *)NULL);
                lin_T_RtChanWaitNode * v_cur = (((v_uniqChans)[v_ri]))->f_waiters;
                lin_T_RtChanWaitNode * v_target = (&(((v_waitNodes)[v_ri])));
                while ((!(((v_cur) == NULL)))) {
                    if ((((int64_t)(uintptr_t)(v_cur)) == ((int64_t)(uintptr_t)(v_target)))) {
                        if (((v_prev) == NULL)) {
                            (((v_uniqChans)[v_ri]))->f_waiters = (v_cur)->f_next;
                        } else {
                            (v_prev)->f_next = (v_cur)->f_next;
                        }
                        break;
                    }
                    v_prev = v_cur;
                    v_cur = (v_cur)->f_next;
                }
                v_ri += ((int64_t)1);
            }
            lin_fn_SelectUnlockAll(v_uniqChans, v_uniqCount);
        }
        _lin_b1 = (-((int64_t)1));
    }
    int64_t _lin_ret = _lin_b1;
    return _lin_ret;
}

static void lin_fn_DeferResetThread(void) {
    {
        lin_g_gDeferBuf = ((uint8_t *)NULL);
        lin_g_gDeferCap = ((size_t)(((int64_t)0)));
        lin_g_gDeferUsed = ((size_t)(((int64_t)0)));
        lin_g_gDeferTopOff = ((size_t)(((int64_t)0)));
    }
}

static void lin_fn_LinTaskRecoverTramp(void * v_rawTask) {
    {
        lin_T_RtTask v_t = (*(((lin_T_RtTask *)(v_rawTask))));
        ((v_t).f_fn)((v_t).f_env, (v_t).f_res);
    }
}

static void lin_fn_DeferMarkGcEntries(void) {
    {
        if (((lin_g_gDeferBuf) == NULL)) {
            return;
        }
        int64_t v_off = ((int64_t)(lin_g_gDeferTopOff));
        while ((v_off != ((int64_t)0))) {
            lin_T_RtDeferEntry v_de = (*(((lin_T_RtDeferEntry *)(((lin_g_gDeferBuf) + (v_off))))));
            if (((!((((v_de).f_trace) == NULL))) && (((int64_t)((v_de).f_envSize)) > ((int64_t)0)))) {
                ((v_de).f_trace)(((void *)(((((lin_g_gDeferBuf) + (v_off))) + (((int64_t)sizeof(lin_T_RtDeferEntry)))))));
            }
            v_off = ((int64_t)((v_de).f_prevTopOff));
        }
    }
}

static int lin_fn_PlatCmpRtStr(lin_T_RtString v_a, lin_T_RtString v_b) {
    int _lin_b1 = {0};
    {
        int64_t _lin_b2 = {0};
        if (((v_a).f_len < (v_b).f_len)) {
            _lin_b2 = (v_a).f_len;
        } else {
            _lin_b2 = (v_b).f_len;
        }
        int64_t v_minLen = _lin_b2;
        if ((((v_minLen > ((int64_t)0)) && (!((((v_a).f_data) == NULL)))) && (!((((v_b).f_data) == NULL))))) {
            int v_cmp = memcmp(((void *)((v_a).f_data)), ((void *)((v_b).f_data)), ((size_t)(v_minLen)));
            if ((v_cmp != ((int)(((int64_t)0))))) {
                int _lin_ret = v_cmp;
                return _lin_ret;
            }
        }
        if (((v_a).f_len < (v_b).f_len)) {
            int _lin_ret = ((int)((-(((int64_t)1)))));
            return _lin_ret;
        }
        if (((v_a).f_len > (v_b).f_len)) {
            int _lin_ret = ((int)(((int64_t)1)));
            return _lin_ret;
        }
        _lin_b1 = ((int)(((int64_t)0)));
    }
    int _lin_ret = _lin_b1;
    return _lin_ret;
}

static void lin_fn_SelectUnlockAll(lin_T_RtChannel * * v_uniqChans, int64_t v_uniqCount) {
    {
        int64_t v_i = (v_uniqCount - ((int64_t)1));
        while ((v_i >= ((int64_t)0))) {
            lin_plat_chan_unlock((((v_uniqChans)[v_i]))->f_osSync);
            v_i -= ((int64_t)1);
        }
    }
}

#endif
#endif
