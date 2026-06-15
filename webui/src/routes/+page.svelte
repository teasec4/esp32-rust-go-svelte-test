<script>
    const SERVER = "http://localhost:8080";

    let status = $state("");
    let loading = $state(false);

    async function send(action) {
        loading = true;
        status = "";
        try {
            const res = await fetch(`${SERVER}/api/command`, {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({ role: "robot", action }),
            });
            if (res.ok) {
                status = `✓ ${action}`;
            } else {
                status = `✗ ошибка сервера`;
            }
        } catch {
            status = "✗ нет связи с сервером";
        } finally {
            loading = false;
        }
    }
</script>

<svelte:head>
    <title>Robot Control</title>
</svelte:head>

<main>
    <h1>🦾 Robot</h1>

    <div class="buttons">
        <button class="btn left" onclick={() => send("left")} disabled={loading}
            >⬅ Left</button
        >

        <button
            class="btn center"
            onclick={() => send("center")}
            disabled={loading}>🎯 Center</button
        >

        <button
            class="btn right"
            onclick={() => send("right")}
            disabled={loading}>Right ➡</button
        >
    </div>

    {#if status}
        <p class="status">{status}</p>
    {/if}
</main>

<style>
    main {
        display: flex;
        flex-direction: column;
        align-items: center;
        gap: 2rem;
        font-family: system-ui, sans-serif;
        margin-top: 15vh;
    }

    h1 {
        font-size: 2.5rem;
        margin: 0;
    }

    .buttons {
        display: flex;
        gap: 1rem;
        flex-wrap: wrap;
        justify-content: center;
    }

    .btn {
        font-size: 1.4rem;
        padding: 1rem 2rem;
        border: none;
        border-radius: 14px;
        color: #fff;
        cursor: pointer;
        transition:
            transform 0.1s,
            opacity 0.2s;
    }

    .btn:active {
        transform: scale(0.94);
    }

    .btn:disabled {
        opacity: 0.5;
        cursor: not-allowed;
    }

    .left {
        background: #ef4444;
    }
    .center {
        background: #3b82f6;
    }
    .right {
        background: #22c55e;
    }

    .status {
        font-size: 1.2rem;
        color: #6b7280;
    }
</style>
