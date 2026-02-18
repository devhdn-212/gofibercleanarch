<script lang="ts">
    import { onMount } from "svelte";
    import { z } from "zod";
    import { toast } from "svelte-sonner";
    import { auth } from "../utils/auth.svelte";
    import { apiFetch } from "../utils/api";

    // Type Definitions
    type Item = {
        id: string;
        name: string;
        type: string;
        description: string;
        currency: string;
        qty: number;
        price: number;
        status: string;
        image: string;
    };

    // Zod Schema
    const itemSchema = z.object({
        name: z.string().min(1, "Name is required"),
        type: z.enum(["stock", "nonstock"]),
        description: z.string().min(1, "Description is required"),
        currency: z.literal("IDR"),
        qty: z.number().min(0),
        price: z.number().min(0),
        status: z.enum(["Y", "N"]),
    });

    let items = $state<Item[]>([]);
    let isLoading = $state(false);
    let showModal = $state(false);
    let editingItem = $state<Item | null>(null);
    let errors = $state<Record<string, string>>({});
    let searchTerm = $state("");

    // Form Fields
    let formName = $state("");
    let formType = $state("stock");
    let formDesc = $state("");
    let formCurrency = $state("IDR");
    let formQty = $state(0);
    let formPrice = $state(0);
    let formStatus = $state("Y");
    let formImage = $state<File | null>(null);

    async function fetchItems() {
        isLoading = true;
        try {
            const res = await apiFetch("http://localhost:3000/api/items");
            if (res.ok) {
                items = await res.json();
            } else {
                toast.error("Failed to fetch items");
            }
        } catch (e) {
            toast.error("Network error");
        } finally {
            isLoading = false;
        }
    }

    onMount(fetchItems);

    function openModal(item: Item | null = null) {
        editingItem = item;
        errors = {};
        if (item) {
            formName = item.name;
            formType = item.type;
            formDesc = item.description;
            formCurrency = item.currency;
            formQty = item.qty;
            formPrice = item.price;
            formStatus = item.status;
            formImage = null; // Don't preload file object
        } else {
            formName = "";
            formType = "stock";
            formDesc = "";
            formCurrency = "IDR";
            formQty = 0;
            formPrice = 0;
            formStatus = "Y";
            formImage = null;
        }
        showModal = true;
    }

    function closeModal() {
        showModal = false;
    }

    async function handleSubmit(e: Event) {
        e.preventDefault();

        // Validation
        const result = itemSchema.safeParse({
            name: formName,
            type: formType,
            description: formDesc,
            currency: formCurrency,
            qty: formQty,
            price: formPrice,
            status: formStatus,
        });

        if (!result.success) {
            const formattedErrors: Record<string, string> = {};
            result.error.issues.forEach((issue) => {
                formattedErrors[issue.path[0] as string] = issue.message;
            });
            errors = formattedErrors;
            return;
        }

        // Image validation for new items
        if (!editingItem && !formImage) {
            errors = { ...errors, image: "Image is required" };
            return;
        }

        const formData = new FormData();
        formData.append("name", formName);
        formData.append("type", formType);
        formData.append("description", formDesc);
        formData.append("currency", formCurrency);
        formData.append("qty", formQty.toString());
        formData.append("price", formPrice.toString());
        formData.append("status", formStatus);
        if (formImage) {
            formData.append("image", formImage);
        }

        const url = editingItem
            ? `http://localhost:3000/api/items/${editingItem.id}`
            : "http://localhost:3000/api/items";

        const method = editingItem ? "PUT" : "POST";

        try {
            const res = await apiFetch(url, {
                method,
                body: formData,
            });

            if (res.ok) {
                toast.success(editingItem ? "Item updated" : "Item created");
                closeModal();
                fetchItems();
            } else {
                const data = await res.json();
                toast.error(data.error || "Operation failed");
            }
        } catch (err) {
            toast.error("Network error");
        }
    }

    async function handleDelete(id: string) {
        if (!confirm("Are you sure?")) return;
        try {
            const res = await apiFetch(
                `http://localhost:3000/api/items/${id}`,
                {
                    method: "DELETE",
                },
            );
            if (res.ok) {
                toast.success("Item deleted");
                fetchItems();
            } else {
                toast.error("Failed to delete");
            }
        } catch (err) {
            toast.error("Network error");
        }
    }

    let sortColumn = $state("name");
    let sortDirection = $state("asc");
    let filterType = $state("all"); // all, stock, nonstock

    function formatCurrency(amount: number) {
        return new Intl.NumberFormat("id-ID", {
            style: "currency",
            currency: "IDR",
        }).format(amount);
    }

    function toggleSort(column: string) {
        if (sortColumn === column) {
            sortDirection = sortDirection === "asc" ? "desc" : "asc";
        } else {
            sortColumn = column;
            sortDirection = "asc";
        }
    }

    let filteredItems = $derived.by(() => {
        let res = (items || []).filter((i) => {
            const matchesSearch = i.name
                .toLowerCase()
                .includes(searchTerm.toLowerCase());
            const matchesType = filterType === "all" || i.type === filterType;
            return matchesSearch && matchesType;
        });

        res.sort((a, b) => {
            let valA = a[sortColumn as keyof Item];
            let valB = b[sortColumn as keyof Item];

            if (typeof valA === "string") valA = valA.toLowerCase();
            if (typeof valB === "string") valB = valB.toLowerCase();

            if (valA < valB) return sortDirection === "asc" ? -1 : 1;
            if (valA > valB) return sortDirection === "asc" ? 1 : -1;
            return 0;
        });

        return res;
    });

    let totalRecords = $derived(filteredItems.length);
</script>

<div class="row mb-3">
    <div class="col">
        <h2>Master Barang</h2>
    </div>
    <div class="col-auto">
        <button
            class="btn btn-secondary me-2"
            onclick={() =>
                window.open(
                    "http://localhost:3000/api/items/export/pdf?token=" +
                        auth.accessToken,
                    "_blank",
                )}>Export PDF</button
        >
        <button class="btn btn-primary" onclick={() => openModal()}
            >Add New</button
        >
    </div>
</div>

<div class="row mb-3">
    <div class="col-md-4">
        <input
            type="text"
            class="form-control"
            placeholder="Search..."
            bind:value={searchTerm}
        />
    </div>
    <div class="col-md-3">
        <select class="form-select" bind:value={filterType}>
            <option value="all">All Types</option>
            <option value="stock">Stock</option>
            <option value="nonstock">Non-Stock</option>
        </select>
    </div>
    <div class="col-md-5 text-end align-self-center">
        <strong>Total Records: {totalRecords}</strong>
    </div>
</div>

<div class="table-responsive" style="max-height: 500px; overflow-y: auto;">
    <table class="table table-bordered table-hover">
        <thead
            class="table-light"
            style="position: sticky; top: 0; z-index: 1;"
        >
            <tr>
                <th>Image</th>
                <th onclick={() => toggleSort("name")} style="cursor: pointer;"
                    >Name {sortColumn === "name"
                        ? sortDirection === "asc"
                            ? "▲"
                            : "▼"
                        : ""}</th
                >
                <th onclick={() => toggleSort("type")} style="cursor: pointer;"
                    >Type {sortColumn === "type"
                        ? sortDirection === "asc"
                            ? "▲"
                            : "▼"
                        : ""}</th
                >
                <th>Description</th>
                <th onclick={() => toggleSort("price")} style="cursor: pointer;"
                    >Price (IDR) {sortColumn === "price"
                        ? sortDirection === "asc"
                            ? "▲"
                            : "▼"
                        : ""}</th
                >
                <th onclick={() => toggleSort("qty")} style="cursor: pointer;"
                    >Qty {sortColumn === "qty"
                        ? sortDirection === "asc"
                            ? "▲"
                            : "▼"
                        : ""}</th
                >
                <th
                    onclick={() => toggleSort("status")}
                    style="cursor: pointer;"
                    >Status {sortColumn === "status"
                        ? sortDirection === "asc"
                            ? "▲"
                            : "▼"
                        : ""}</th
                >
                <th>Actions</th>
            </tr>
        </thead>
        <tbody>
            {#each filteredItems as item}
                <tr>
                    <td>
                        {#if item.image}
                            <img
                                src="http://localhost:3000/uploads/{item.image}"
                                alt={item.name}
                                style="width: 50px; height: 50px; object-fit: cover;"
                            />
                        {/if}
                    </td>
                    <td>{item.name}</td>
                    <td>{item.type}</td>
                    <td>{item.description}</td>
                    <td>{formatCurrency(item.price)}</td>
                    <td>{item.qty}</td>
                    <td>
                        {#if item.status === "Y"}
                            <span class="badge bg-success">ACTIVE</span>
                        {:else}
                            <span class="badge bg-secondary">DEACTIVE</span>
                        {/if}
                    </td>
                    <td>
                        <button
                            class="btn btn-sm btn-warning me-1"
                            onclick={() => openModal(item)}>Edit</button
                        >
                        <button
                            class="btn btn-sm btn-danger"
                            onclick={() => handleDelete(item.id)}>Delete</button
                        >
                    </td>
                </tr>
            {/each}
        </tbody>
    </table>
</div>

{#if showModal}
    <div class="modal show d-block" style="background: rgba(0,0,0,0.5)">
        <div class="modal-dialog">
            <div class="modal-content">
                <div class="modal-header">
                    <h5 class="modal-title">
                        {editingItem ? "Edit Item" : "New Item"}
                    </h5>
                    <button
                        type="button"
                        class="btn-close"
                        aria-label="Close"
                        onclick={closeModal}
                    ></button>
                </div>
                <div class="modal-body">
                    <form onsubmit={handleSubmit}>
                        <div class="mb-3">
                            <label class="form-label" for="nameInput"
                                >Name</label
                            >
                            <input
                                id="nameInput"
                                type="text"
                                class="form-control {errors.name
                                    ? 'is-invalid'
                                    : ''}"
                                bind:value={formName}
                            />
                            {#if errors.name}<div class="invalid-feedback">
                                    {errors.name}
                                </div>{/if}
                        </div>
                        <div class="mb-3">
                            <label class="form-label" for="typeSelect"
                                >Type</label
                            >
                            <select
                                id="typeSelect"
                                class="form-select"
                                bind:value={formType}
                            >
                                <option value="stock">Stock</option>
                                <option value="nonstock">Non-Stock</option>
                            </select>
                        </div>
                        <div class="mb-3">
                            <label class="form-label" for="descInput"
                                >Description</label
                            >
                            <textarea
                                id="descInput"
                                class="form-control {errors.description
                                    ? 'is-invalid'
                                    : ''}"
                                bind:value={formDesc}
                            ></textarea>
                            {#if errors.description}<div
                                    class="invalid-feedback"
                                >
                                    {errors.description}
                                </div>{/if}
                        </div>
                        <div class="row">
                            <div class="col-md-6 mb-3">
                                <label class="form-label" for="currencyInput"
                                    >Currency</label
                                >
                                <input
                                    id="currencyInput"
                                    type="text"
                                    class="form-control"
                                    value="IDR"
                                    readonly
                                />
                            </div>
                            <div class="col-md-6 mb-3">
                                <label class="form-label" for="priceInput"
                                    >Price</label
                                >
                                <input
                                    id="priceInput"
                                    type="number"
                                    class="form-control {errors.price
                                        ? 'is-invalid'
                                        : ''}"
                                    bind:value={formPrice}
                                />
                                {#if errors.price}<div class="invalid-feedback">
                                        {errors.price}
                                    </div>{/if}
                            </div>
                        </div>
                        <div class="mb-3">
                            <label class="form-label" for="qtyInput">Qty</label>
                            <input
                                id="qtyInput"
                                type="number"
                                class="form-control {errors.qty
                                    ? 'is-invalid'
                                    : ''}"
                                bind:value={formQty}
                            />
                            {#if errors.qty}<div class="invalid-feedback">
                                    {errors.qty}
                                </div>{/if}
                        </div>
                        <div class="mb-3">
                            <label class="form-label" for="statusSelect"
                                >Status</label
                            >
                            <select
                                id="statusSelect"
                                class="form-select"
                                bind:value={formStatus}
                            >
                                <option value="Y">Active</option>
                                <option value="N">Deactive</option>
                            </select>
                        </div>
                        <div class="mb-3">
                            <label class="form-label" for="imageInput"
                                >Image</label
                            >
                            <!-- svelte-ignore a11y_no_onchange -->
                            <input
                                id="imageInput"
                                type="file"
                                class="form-control {errors.image
                                    ? 'is-invalid'
                                    : ''}"
                                onchange={(e) => {
                                    const target = e.target as HTMLInputElement;
                                    if (target.files)
                                        formImage = target.files[0];
                                }}
                            />
                            {#if errors.image}<div class="invalid-feedback">
                                    {errors.image}
                                </div>{/if}
                        </div>

                        <div class="d-flex justify-content-end">
                            <button
                                type="button"
                                class="btn btn-secondary me-2"
                                onclick={closeModal}>Cancel</button
                            >
                            <button type="submit" class="btn btn-primary"
                                >Save</button
                            >
                        </div>
                    </form>
                </div>
            </div>
        </div>
    </div>
{/if}
