import React from "react";
import HeaderButton from "./HeaderButton/HeaderButton";
import HeaderList from "./HeaderList/HeaderList";
import { Link } from "react-router-dom";

const Header = () => {
  const handleButtonClick = (buttonName) => {
    console.log(`${buttonName} clicked`);
  };

  return (
    <header>
      <Link to="/">
        <img src="/image.png" className="logo" alt="Logo" />{" "}
      </Link>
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
