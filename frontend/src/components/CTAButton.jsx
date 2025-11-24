import React from "react";
import { store } from "../store/store";
import { useSelector, useDispatch } from "react-redux";
import { useState } from "react";
import { HeaderListInfo } from "./HeaderList/HeaderList";
import Modal from "./Modal/Modal";

const CTAButton = () => {
  const userId = useSelector((state) => state.user.id);
  const [isAuthorized, setAuthorized] = useState(false);
  const [isLogInModalOpened, setLogInModalOpened] = useState(false);
  const openLogInModalOpened = () => setLogInModalOpened(true);
  const closeLogInModalOpened = () => setLogInModalOpened;

  const handleStartClick = () => {
    console.log("start cook button click");
    if (!userId) {
      openLogInModalOpened();
      return;
    }
    console.log("authorized");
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
