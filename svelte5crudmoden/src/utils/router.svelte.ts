
export const router = $state({
    path: window.location.pathname
});

export function navigate(path: string) {
    history.pushState(null, '', path);
    router.path = path;
}

window.onpopstate = () => {
    router.path = window.location.pathname;
};
