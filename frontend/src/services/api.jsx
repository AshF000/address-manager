
const API_BASE_URL = "http://localhost:8080/api";

async function request(endpoint, options = {}) {
  const token = localStorage.getItem("token");

  const response = await fetch(`${API_BASE_URL}${endpoint}`, {
    ...options,
    headers: {
      "Content-Type": "application/json",
      ...(token && { Authorization: `Bearer ${token}` }),
      ...options.headers,
    },
  });

  const data = await response.json();

  if (!response.ok) {
    throw new Error(data.error || data.message || "Something went wrong");
  }

  return data;
}

export const api = {
  register: (userData) =>
    request("/auth/register", {
      method: "POST",
      body: JSON.stringify(userData),
    }),

  login: async (credentials) => {
    const data = await request("/auth/login", {
      method: "POST",
      body: JSON.stringify(credentials),
    });

    localStorage.setItem("token", data.access_token);
    localStorage.setItem("user", JSON.stringify(data.user));

    return data;
  },

  logout: () => {
    localStorage.removeItem("token");
    localStorage.removeItem("user");
  },

  getAddresses: () => request("/addresses"),

  createAddress: (addressData) =>
    request("/addresses", {
      method: "POST",
      body: JSON.stringify(addressData),
    }),

  getAddress: (id) => request(`/addresses/${id}`),

  updateAddress: (id, addressData) =>
    request(`/addresses/${id}`, {
      method: "PUT",
      body: JSON.stringify(addressData),
    }),

  deleteAddress: (id) =>
    request(`/addresses/${id}`, {
      method: "DELETE",
    }),
};
