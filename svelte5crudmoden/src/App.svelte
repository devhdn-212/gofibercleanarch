<script>
  import { router, navigate } from "./utils/router.svelte";
  import { auth } from "./utils/auth.svelte";
  import Navbar from "./components/Navbar.svelte";
  import Login from "./pages/Login.svelte";
  import Dashboard from "./pages/Dashboard.svelte";
  import MasterBarang from "./pages/MasterBarang.svelte";
  import { Toaster } from "svelte-sonner";

  $effect(() => {
    if (!auth.accessToken && router.path !== "/login") {
      navigate("/login");
    }
  });

  let Component = $derived.by(() => {
    if (!auth.accessToken) return Login;
    switch (router.path) {
      case "/login":
        return Login;
      case "/dashboard":
        return Dashboard;
      case "/master/barang":
        return MasterBarang;
      default:
        return Dashboard;
    }
  });
</script>

<Toaster />

{#if auth.accessToken && router.path !== "/login"}
  <Navbar />
{/if}

<div class="container-fluid">
  <Component />
</div>
