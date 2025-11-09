// import React from "react";
// import HeaderButton from "./HeaderButton/HeaderButton";

// const Header = () => {
//   const handleButtonClick = (buttonName) => {
//     console.log(`${buttonName} clicked`);
//   };
//   const contactsButtonName = "contacts";
//   const aboutUsButtonName = "about us";
//   const documentationButtonName = "documentation";
//   const loginButtonName = "log in";

//   return (
//     <header>
//       <img src="/image.png" className="logo" alt="Logo" />
//       <nav>
//         <ul>
//           <li>
//             <HeaderButton
//               text={contactsButtonName}
//               onClick={() => handleButtonClick(contactsButtonName)}
//             />
//           </li>
//           <li>
//             <HeaderButton
//               text={aboutUsButtonName}
//               onClick={() => handleButtonClick(aboutUsButtonName)}
//             />
//           </li>
//           <li>
//             <HeaderButton
//               text={documentationButtonName}
//               onClick={() => handleButtonClick(documentationButtonName)}
//             />
//           </li>
//           <li>
//             <HeaderButton
//               text={loginButtonName}
//               onClick={() => handleButtonClick(loginButtonName)}
//             />
//           </li>
//         </ul>
//         <button className="user-icon-button">
//           <img src="/login-logo.png" className="login-img" alt="Login" />
//         </button>
//       </nav>
//     </header>
//   );
// };

// export default Header;

import React from "react";
import HeaderButton from "./HeaderButton/HeaderButton";
import HeaderList from "./HeaderList/HeaderList";

const Header = () => {
  const handleButtonClick = (buttonName) => {
    console.log(`${buttonName} clicked`);
  };
  const contactsButtonName = "contacts";
  const aboutUsButtonName = "about us";
  const documentationButtonName = "documentation";
  const loginButtonName = "log in";

  const HeaderButtons = [
    { text: contactsButtonName },
    { text: aboutUsButtonName },
    { text: documentationButtonName },
    { text: loginButtonName },
  ];

  return (
    <header>
      <img src="/image.png" className="logo" alt="Logo" />
      <nav>
        <HeaderList buttonNames={HeaderButtons} />
        <button className="user-icon-button">
          <img src="/login-logo.png" className="login-img" alt="Login" />
        </button>
      </nav>
    </header>
  );
};

export default Header;
