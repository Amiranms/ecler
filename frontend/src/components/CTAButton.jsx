import React from "react";
import { store } from "../store/store";
import { useSelector, useDispatch } from "react-redux";
import { useState } from "react";
import { HeaderListInfo } from "./HeaderList/HeaderList";
import Modal from "./Modal/Modal";

const CTAButton = () => {
  const logged = useSelector((state) => state.user.logged);
  const [isAuthorized, setAuthorized] = useState(false);
  const [isLogInModalOpened, setLogInModalOpened] = useState(false);
  const openLogInModalOpened = () => setLogInModalOpened(true);
  const closeLogInModalOpened = () => setLogInModalOpened;

  const handleStartClick = () => {
    if (!logged) {
      openLogInModalOpened();
      return;
    }
    setAuthorized(true);
  };

  return (
    <div>
      <button className="cta-button" onClick={handleStartClick}>
        start cook
      </button>
      <Modal isOpen={isLogInModalOpened} onClose={closeLogInModalOpened}>
        {/* {HeaderListInfo.loginButtonName.description} */}
        {HeaderListInfo.loginButtonName.data}
      </Modal>
    </div>
  );
};

export default CTAButton;
