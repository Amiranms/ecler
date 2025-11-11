import React from "react";
import HeaderButton from "./HeaderButton/HeaderButton";
import HeaderList from "./HeaderList/HeaderList";

const Header = () => {
  const handleButtonClick = (buttonName) => {
    console.log(`${buttonName} clicked`);
  };

  return (
    <header>
      <img src="/image.png" className="logo" alt="Logo" />
      <nav>
        <HeaderList />
        <button className="user-icon-button">
          <img src="/login-logo.png" className="login-img" alt="Login" />
        </button>
      </nav>
    </header>
  );
};

export default Header;
