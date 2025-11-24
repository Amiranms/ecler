import { createSlice } from "@reduxjs/toolkit";

const userSlice = createSlice({
  name: "user",

  initialState: {
    id: null,
    currentUser: null,
    isLoggedIn: false,
    srcImg: null,
  },

  reducers: {
    setUser(state, action) {
      let p = action.payload;
      state.currentUser = p.currentUser;
      state.isLoggedIn = true;
      state.srcImg = p.srcImg;
      state.id = p.id;
    },

    clearUser(state) {
      state.currentUser = null;
      state.isLoggedIn = false;
      state.srcImg = null;
      state.id = null;
    },
  },
});

export const { setUser, clearUser } = userSlice.actions;
export default userSlice.reducer;
