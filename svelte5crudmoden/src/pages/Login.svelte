<script lang="ts">
    import { z } from "zod";
    import { toast } from "svelte-sonner";
    import { login } from "../utils/auth.svelte";
    import { navigate } from "../utils/router.svelte";

    const schema = z.object({
        username: z
            .string()
            .min(1, "Username is required")
            .max(20)
            .regex(/^[a-z0-9]+$/, "Username must be a-z0-9"),
        password: z.string().min(1, "Password is required").max(50),
    });

    let username = $state("");
    let password = $state("");
    let errors = $state<Record<string, string>>({});

    async function handleSubmit(event: Event) {
        event.preventDefault();

        const result = schema.safeParse({ username, password });
        if (!result.success) {
            const formattedErrors: Record<string, string> = {};
            result.error.issues.forEach((issue) => {
                formattedErrors[issue.path[0] as string] = issue.message;
            });
            errors = formattedErrors;
            return;
        }
        errors = {};

        try {
            const res = await fetch("http://localhost:3000/login", {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({ username, password }),
            });

            const data = await res.json();

            if (!res.ok) {
                toast.error(data.error || "Login failed");
                return;
            }

            login(data.access_token, data.refresh_token);
            toast.success("Login successful");
            navigate("/dashboard");
        } catch (err) {
            console.error(err);
            toast.error("Network error");
        }
    }
</script>

<div class="d-flex justify-content-center align-items-center vh-100 bg-light">
    <div class="card p-4 shadow" style="width: 400px;">
        <h3 class="text-center mb-4">Login</h3>
        <form onsubmit={handleSubmit}>
            <div class="mb-3">
                <label for="username" class="form-label">Username</label>
                <input
                    type="text"
                    class="form-control {errors.username ? 'is-invalid' : ''}"
                    id="username"
                    bind:value={username}
                />
                {#if errors.username}
                    <div class="invalid-feedback">{errors.username}</div>
                {/if}
            </div>
            <div class="mb-3">
                <label for="password" class="form-label">Password</label>
                <input
                    type="password"
                    class="form-control {errors.password ? 'is-invalid' : ''}"
                    id="password"
                    bind:value={password}
                />
                {#if errors.password}
                    <div class="invalid-feedback">{errors.password}</div>
                {/if}
            </div>
            <button type="submit" class="btn btn-primary w-100">Login</button>
        </form>
    </div>
</div>
