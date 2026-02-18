import { auth, login, logout } from './auth.svelte';
import { navigate, router } from './router.svelte';

let isRefreshing = false;
let refreshSubscribers: ((token: string) => void)[] = [];

function onRefreshed(token: string) {
    refreshSubscribers.map((callback) => callback(token));
    refreshSubscribers = [];
}

function addRefreshSubscriber(callback: (token: string) => void) {
    refreshSubscribers.push(callback);
}

export async function apiFetch(url: string, options: RequestInit = {}) {
    const getHeaders = (token: string) => {
        const headers = new Headers(options.headers || {});
        if (token) {
            headers.set('Authorization', `Bearer ${token}`);
        }
        return headers;
    };

    const config = {
        ...options,
        headers: getHeaders(auth.accessToken)
    };

    try {
        const response = await fetch(url, config);

        if (response.status === 401) {
            if (!auth.refreshToken) {
                logout();
                navigate('/login');
                return response;
            }

            if (isRefreshing) {
                return new Promise((resolve) => {
                    addRefreshSubscriber((newToken) => {
                        const newConfig = {
                            ...options,
                            headers: getHeaders(newToken)
                        };
                        resolve(fetch(url, newConfig));
                    });
                });
            }

            isRefreshing = true;

            try {
                const refreshRes = await fetch('http://localhost:3000/refresh', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ refresh_token: auth.refreshToken })
                });

                if (refreshRes.ok) {
                    const data = await refreshRes.json();
                    login(data.access_token, data.refresh_token);
                    onRefreshed(data.access_token);
                    isRefreshing = false;

                    // Retry original request
                    const newConfig = {
                        ...options,
                        headers: getHeaders(data.access_token)
                    };
                    return fetch(url, newConfig);
                } else {
                    isRefreshing = false;
                    logout();
                    navigate('/login');
                    return response;
                }
            } catch (refreshErr) {
                isRefreshing = false;
                logout();
                navigate('/login');
                return response;
            }
        }

        return response;
    } catch (error) {
        throw error;
    }
}
