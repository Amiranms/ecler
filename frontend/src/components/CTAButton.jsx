import React from "react";
import { store } from "../store/store";
import { useSelector, useDispatch } from "react-redux";
import { useState } from "react";
import { HeaderListInfo } from "./HeaderList/HeaderList";
import Modal from "./Modal/Modal";
import { signIn } from "../api/auth";


async function handleLogin({ email, password }) {
  try {
    const data = await signIn({ email, password });
    return data;        
  } catch (e) {
    console.error(e);
    return undefined              
  }
}

const CTAButton = () => {
  const logged = useSelector((state) => state.user.logged);
  const [isAuthorized, setAuthorized] = useState(false);
  const [isLogInModalOpened, setLogInModalOpened] = useState(false);
  const openLogInModalOpened = () => setLogInModalOpened(true);
  const closeLogInModalOpened = () => setLogInModalOpened(false);


  async function handleStartClick (){
    if (!logged) {
      const data = await handleLogin({ email: "amiran@gmail.com", password: "amiran" })
      console.log(data)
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
