
export const auth = $state({
    accessToken: localStorage.getItem('token') || '',
    refreshToken: localStorage.getItem('refresh_token') || ''
});

export function login(accessToken: string, refreshToken: string) {
    auth.accessToken = accessToken;
    auth.refreshToken = refreshToken;
    localStorage.setItem('token', accessToken);
    localStorage.setItem('refresh_token', refreshToken);
}

export function logout() {
    auth.accessToken = '';
    auth.refreshToken = '';
    localStorage.removeItem('token');
    localStorage.removeItem('refresh_token');
}
