import { useEffect, useState } from "react";
import Navbar from "../components/Navbar";
import AddressForm from "../components/AddressForm";
import { api } from "../services/api";

function Dashboard() {
  const [addresses, setAddresses] = useState([]);
  const [showForm, setShowForm] = useState(false);
  const [editingAddress, setEditingAddress] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");

  async function loadAddresses() {
    try {
      setError("");
      const data = await api.getAddresses();
      setAddresses(data.addresses || []);
    } catch (err) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  }

useEffect(() => {
  let ignore = false;

  async function fetchAddresses() {
    try {
      const data = await api.getAddresses();

      if (!ignore) {
        setAddresses(data.addresses || []);
      }
    } catch (err) {
      if (!ignore) {
        setError(err.message);
      }
    } finally {
      if (!ignore) {
        setLoading(false);
      }
    }
  }

  fetchAddresses();

  return () => {
    ignore = true;
  };
}, []);

  async function handleSave(formData) {
    try {
      setError("");
      setSuccess("");

      if (editingAddress) {
        await api.updateAddress(editingAddress.id, formData);
        setSuccess("Address updated successfully!");
      } else {
        await api.createAddress(formData);
        setSuccess("Address created successfully!");
      }

      setShowForm(false);
      setEditingAddress(null);
      await loadAddresses();
    } catch (err) {
      setError(err.message);
    }
  }

  function handleEdit(address) {
    setEditingAddress(address);
    setShowForm(true);
    setSuccess("");
    setError("");
  }

  async function handleDelete(id) {
    const confirmed = window.confirm(
      "Are you sure you want to delete this address?",
    );

    if (!confirmed) return;

    try {
      setError("");
      setSuccess("");

      await api.deleteAddress(id);
      setSuccess("Address deleted successfully!");
      await loadAddresses();
    } catch (err) {
      setError(err.message);
    }
  }

  function handleCancel() {
    setShowForm(false);
    setEditingAddress(null);
  }

  return (
    <>
      <Navbar />

      <main className="dashboard">
        <div className="dashboard-header">
          <div>
            <h1>My Addresses</h1>
            <p>Manage all your saved addresses in one place.</p>
          </div>

          {!showForm && (
            <button
              className="add-btn"
              onClick={() => {
                setEditingAddress(null);
                setShowForm(true);
                setError("");
                setSuccess("");
              }}
            >
              + Add Address
            </button>
          )}
        </div>

        {error && <div className="error-message">{error}</div>}
        {success && <div className="success-message">{success}</div>}

        {showForm && (
          <section className="form-card">
            <h2>{editingAddress ? "Edit Address" : "Add New Address"}</h2>

            <AddressForm
              key={editingAddress?.id ?? "new"}
              initialData={editingAddress}
              onSubmit={handleSave}
              onCancel={handleCancel}
            />
          </section>
        )}

        {loading ? (
          <p>Loading addresses...</p>
        ) : addresses.length === 0 ? (
          <div className="empty-state">
            <h2>No addresses yet</h2>
            <p>Add your first address to get started.</p>
          </div>
        ) : (
          <div className="address-grid">
            {addresses.map((address) => (
              <article className="address-card" key={address.id}>
                <div className="address-card-header">
                  <h2>{address.label}</h2>
                  <span>#{address.id}</span>
                </div>

                <p>{address.address_line}</p>
                <p>
                  {address.city}, {address.country}
                </p>

                {address.postal_code && (
                  <p>Postal Code: {address.postal_code}</p>
                )}

                <div className="address-actions">
                  <button
                    className="edit-btn"
                    onClick={() => handleEdit(address)}
                  >
                    Edit
                  </button>

                  <button
                    className="delete-btn"
                    onClick={() => handleDelete(address.id)}
                  >
                    Delete
                  </button>
                </div>
              </article>
            ))}
          </div>
        )}
      </main>
    </>
  );
}

export default Dashboard;
