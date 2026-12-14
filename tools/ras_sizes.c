// Compile with: x86_64-w64-mingw32-gcc -D_WIN32_WINNT=0x0A00 -DWINVER=0x0A00 -o ras_sizes.exe ras_sizes.c

#include <stdio.h>
#include <windows.h>
#include <ras.h>
#include <raserror.h>

int main() {
    printf("Windows SDK RAS struct sizes (x64, _WIN32_WINNT=0x%04X):\n\n", _WIN32_WINNT);
    
    printf("sizeof(RASCONNW) = %zu\n", sizeof(RASCONNW));
    printf("sizeof(RASCONNSTATUSW) = %zu\n", sizeof(RASCONNSTATUSW));
    printf("sizeof(RASDIALPARAMSW) = %zu\n", sizeof(RASDIALPARAMSW));
    printf("sizeof(RASCREDENTIALSW) = %zu\n", sizeof(RASCREDENTIALSW));
    printf("sizeof(RAS_STATS) = %zu\n", sizeof(RAS_STATS));
    
    printf("\n// Constants:\n");
    printf("RAS_MaxEntryName = %d\n", RAS_MaxEntryName);
    printf("RAS_MaxDeviceType = %d\n", RAS_MaxDeviceType);
    printf("RAS_MaxDeviceName = %d\n", RAS_MaxDeviceName);
    printf("RAS_MaxPhoneNumber = %d\n", RAS_MaxPhoneNumber);
    printf("UNLEN = %d\n", UNLEN);
    printf("PWLEN = %d\n", PWLEN);
    printf("DNLEN = %d\n", DNLEN);
    printf("MAX_PATH = %d\n", MAX_PATH);
    
    printf("\n// Field offsets in RASCONNW:\n");
    RASCONNW conn = {0};
    printf("offsetof(RASCONNW, dwSize) = %zu\n", (size_t)&conn.dwSize - (size_t)&conn);
    printf("offsetof(RASCONNW, hrasconn) = %zu\n", (size_t)&conn.hrasconn - (size_t)&conn);
    printf("offsetof(RASCONNW, szEntryName) = %zu\n", (size_t)&conn.szEntryName - (size_t)&conn);
    printf("offsetof(RASCONNW, szDeviceType) = %zu\n", (size_t)&conn.szDeviceType - (size_t)&conn);
    printf("offsetof(RASCONNW, szDeviceName) = %zu\n", (size_t)&conn.szDeviceName - (size_t)&conn);
    printf("offsetof(RASCONNW, szPhonebook) = %zu\n", (size_t)&conn.szPhonebook - (size_t)&conn);
    printf("offsetof(RASCONNW, dwSubEntry) = %zu\n", (size_t)&conn.dwSubEntry - (size_t)&conn);
    printf("offsetof(RASCONNW, guidEntry) = %zu\n", (size_t)&conn.guidEntry - (size_t)&conn);
    printf("offsetof(RASCONNW, dwFlags) = %zu\n", (size_t)&conn.dwFlags - (size_t)&conn);
    printf("offsetof(RASCONNW, luid) = %zu\n", (size_t)&conn.luid - (size_t)&conn);

    printf("\n// Field offsets in RASDIALPARAMSW:\n");
    RASDIALPARAMSW params = {0};
    printf("offsetof(RASDIALPARAMSW, dwSize) = %zu\n", (size_t)&params.dwSize - (size_t)&params);
    printf("offsetof(RASDIALPARAMSW, szEntryName) = %zu\n", (size_t)&params.szEntryName - (size_t)&params);
    printf("offsetof(RASDIALPARAMSW, szPhoneNumber) = %zu\n", (size_t)&params.szPhoneNumber - (size_t)&params);
    printf("offsetof(RASDIALPARAMSW, szCallbackNumber) = %zu\n", (size_t)&params.szCallbackNumber - (size_t)&params);
    printf("offsetof(RASDIALPARAMSW, szUserName) = %zu\n", (size_t)&params.szUserName - (size_t)&params);
    printf("offsetof(RASDIALPARAMSW, szPassword) = %zu\n", (size_t)&params.szPassword - (size_t)&params);
    printf("offsetof(RASDIALPARAMSW, szDomain) = %zu\n", (size_t)&params.szDomain - (size_t)&params);
    printf("offsetof(RASDIALPARAMSW, dwSubEntry) = %zu\n", (size_t)&params.dwSubEntry - (size_t)&params);
    printf("offsetof(RASDIALPARAMSW, dwCallbackId) = %zu\n", (size_t)&params.dwCallbackId - (size_t)&params);

    printf("\n// Field offsets in RASCONNSTATUSW:\n");
    RASCONNSTATUSW status = {0};
    printf("offsetof(RASCONNSTATUSW, dwSize) = %zu\n", (size_t)&status.dwSize - (size_t)&status);
    printf("offsetof(RASCONNSTATUSW, rasconnstate) = %zu\n", (size_t)&status.rasconnstate - (size_t)&status);
    printf("offsetof(RASCONNSTATUSW, dwError) = %zu\n", (size_t)&status.dwError - (size_t)&status);
    printf("offsetof(RASCONNSTATUSW, szDeviceType) = %zu\n", (size_t)&status.szDeviceType - (size_t)&status);
    printf("offsetof(RASCONNSTATUSW, szDeviceName) = %zu\n", (size_t)&status.szDeviceName - (size_t)&status);
    printf("offsetof(RASCONNSTATUSW, szPhoneNumber) = %zu\n", (size_t)&status.szPhoneNumber - (size_t)&status);
    
    printf("\n// Field offsets in RASCREDENTIALSW:\n");
    RASCREDENTIALSW creds = {0};
    printf("offsetof(RASCREDENTIALSW, dwSize) = %zu\n", (size_t)&creds.dwSize - (size_t)&creds);
    printf("offsetof(RASCREDENTIALSW, dwMask) = %zu\n", (size_t)&creds.dwMask - (size_t)&creds);
    printf("offsetof(RASCREDENTIALSW, szUserName) = %zu\n", (size_t)&creds.szUserName - (size_t)&creds);
    printf("offsetof(RASCREDENTIALSW, szPassword) = %zu\n", (size_t)&creds.szPassword - (size_t)&creds);
    printf("offsetof(RASCREDENTIALSW, szDomain) = %zu\n", (size_t)&creds.szDomain - (size_t)&creds);
    
    printf("\n// Field offsets in RAS_STATS:\n");
    RAS_STATS stats = {0};
    printf("offsetof(RAS_STATS, dwSize) = %zu\n", (size_t)&stats.dwSize - (size_t)&stats);
    printf("offsetof(RAS_STATS, dwBytesXmited) = %zu\n", (size_t)&stats.dwBytesXmited - (size_t)&stats);
    printf("offsetof(RAS_STATS, dwBytesRcved) = %zu\n", (size_t)&stats.dwBytesRcved - (size_t)&stats);
    
    return 0;
}
