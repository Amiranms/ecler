import React from 'react';

const Header = () => {
  const handleButtonClick = (buttonName) => {
    console.log(`${buttonName} clicked`);
  };

  return (
    <header>
      <img src="/image.png" className="logo" alt="Logo" />
      <nav>
        <ul>
          <li>
            <button 
              className="header-button"
              onClick={() => handleButtonClick('contacts')}
            >
              contacts
            </button>
          </li>
          <li>
            <button 
              className="header-button"
              onClick={() => handleButtonClick('about us')}
            >
              about us
            </button>
          </li>
          <li>
            <button 
              className="header-button"
              onClick={() => handleButtonClick('documentation')}
            >
              documentation
            </button>
          </li>
          <li>
            <button 
              className="header-button"
              onClick={() => handleButtonClick('log in')}
            >
              log in
            </button>
          </li>
        </ul>
        <button className="user-icon-button">
          <img src="/login-logo.png" className="login-img" alt="Login" />
        </button>
      </nav>
    </header>
  );
};

export default Header;