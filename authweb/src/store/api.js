import { createApi, fetchBaseQuery } from "@reduxjs/toolkit/query/react";

export const api = createApi({
  reducerPath: "api",
  baseQuery: fetchBaseQuery({
    baseUrl: "http://localhost:5000/api", // your backend
  }),
  endpoints: (builder) => ({
    getDrones: builder.query({
      query: () => "/drones",
    }),

    addDrone: builder.mutation({
      query: (newDrone) => ({
        url: "/drones",
        method: "POST",
        body: newDrone,
      }),
    }),
  }),
});

export const {
  useGetDronesQuery,
  useAddDroneMutation,
} = api;