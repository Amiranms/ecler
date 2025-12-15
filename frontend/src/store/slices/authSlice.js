import { createSlice } from "@reduxjs/toolkit";
import createUser from "../../entities/User";

const userSlice = createSlice({
  name: "user",

  initialState: {
    currentUser: createUser(),
    logged: false,
  },

  reducers: {
    setUser(state, action) {
      state.currentUser = createUser(action.payload);
      state.logged = true;
    },

    clearUser(state) {
      state.currentUser = createUser();
      state.logged = null;
    },
  },
});

export const { setUser, clearUser } = userSlice.actions;
export default userSlice.reducer;
