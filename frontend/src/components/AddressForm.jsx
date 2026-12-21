
import { useState } from "react";

const initialForm = {
  label: "",
  address_line: "",
  city: "",
  country: "",
  postal_code: "",
};

function AddressForm({ initialData, onSubmit, onCancel }) {
  const [form, setForm] = useState(initialData || initialForm);
  const [loading, setLoading] = useState(false);

  function handleChange(e) {
    setForm({ ...form, [e.target.name]: e.target.value });
  }

  async function handleSubmit(e) {
    e.preventDefault();
    setLoading(true);

    try {
      await onSubmit(form);
    } finally {
      setLoading(false);
    }
  }

  return (
    <form className="address-form" onSubmit={handleSubmit}>
      <label>Address Label</label>
      <input
        name="label"
        value={form.label}
        onChange={handleChange}
        placeholder="Home, Office, etc."
        required
      />

      <label>Address Line</label>
      <textarea
        name="address_line"
        value={form.address_line}
        onChange={handleChange}
        placeholder="House, Road, Area..."
        required
      />

      <label>City</label>
      <input
        name="city"
        value={form.city}
        onChange={handleChange}
        required
      />

      <label>Country</label>
      <input
        name="country"
        value={form.country}
        onChange={handleChange}
        required
      />

      <label>Postal Code</label>
      <input
        name="postal_code"
        value={form.postal_code}
        onChange={handleChange}
      />

      <div className="form-actions">
        <button type="submit" disabled={loading}>
          {loading ? "Saving..." : "Save Address"}
        </button>

        <button
          type="button"
          className="cancel-btn"
          onClick={onCancel}
        >
          Cancel
        </button>
      </div>
    </form>
  );
}

export default AddressForm;
