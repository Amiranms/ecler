import { createSlice } from "@reduxjs/toolkit";
import createUser from "../../entities/User";

const userSlice = createSlice({
  name: "user",

  initialState: {
    currentUser: createUser(),
    logged: false,
    accessToken: "",
  },

  reducers: {
    setUser(state, action) {
      state.currentUser = createUser(action.payload);
      state.logged = true;
      state.accessToken = action.payload.accessToken;
    },

    clearUser(state) {
      state.currentUser = createUser();
      state.logged = null;
      state.accessToken = "";
    },
  },
});

export const { setUser, clearUser } = userSlice.actions;
export default userSlice.reducer;
