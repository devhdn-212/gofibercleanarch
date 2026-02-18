<script>
    import { router, navigate } from "../utils/router.svelte";
    import { logout } from "../utils/auth.svelte";

    function handleLogout() {
        logout();
        navigate("/login");
    }
</script>

<nav class="navbar navbar-expand-lg navbar-dark bg-dark mb-4">
    <div class="container-fluid">
        <a
            class="navbar-brand"
            href="/"
            onclick={(e) => {
                e.preventDefault();
                navigate("/dashboard");
            }}>Admin Panel</a
        >
        <button
            class="navbar-toggler"
            type="button"
            data-bs-toggle="collapse"
            data-bs-target="#navbarNav"
        >
            <span class="navbar-toggler-icon"></span>
        </button>
        <div class="collapse navbar-collapse" id="navbarNav">
            <ul class="navbar-nav me-auto mb-2 mb-lg-0">
                <li class="nav-item">
                    <a
                        class="nav-link {router.path === '/dashboard'
                            ? 'active'
                            : ''}"
                        href="/dashboard"
                        onclick={(e) => {
                            e.preventDefault();
                            navigate("/dashboard");
                        }}>Dashboard</a
                    >
                </li>
                <li class="nav-item">
                    <a
                        class="nav-link {router.path === '/master/barang'
                            ? 'active'
                            : ''}"
                        href="/master/barang"
                        onclick={(e) => {
                            e.preventDefault();
                            navigate("/master/barang");
                        }}>Master Barang</a
                    >
                </li>
            </ul>
            <button class="btn btn-outline-danger" onclick={handleLogout}
                >Logout</button
            >
        </div>
    </div>
</nav>
