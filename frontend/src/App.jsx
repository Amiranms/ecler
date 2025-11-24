import React from "react";
import MainPage from "./pages/MainPage";
import AiChat from "./pages/AiChat";
import { BrowserRouter, Routes, Route } from "react-router-dom";
import { store } from "./store/store";
import "./App.css";

function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<MainPage />} />
        <Route path="/chat" element={<AiChat />} />
      </Routes>
    </BrowserRouter>
  );
}

export default App;
