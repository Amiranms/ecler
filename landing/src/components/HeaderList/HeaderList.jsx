import HeaderButton from "../HeaderButton/HeaderButton";
import { useState } from "react";
import Modal from "../Modal/Modal";

const contactsButtonName = "contacts";
const aboutUsButtonName = "about us";
const documentationButtonName = "documentation";
const loginButtonName = "log in";

const HeaderButtons = [
  { text: contactsButtonName, href: "#contacts" },
  { text: aboutUsButtonName, href: "#contacts" },
  { text: documentationButtonName, href: "#contacts" },
  { text: loginButtonName, href: "#contacts" },
];

export default function HeaderList() {
  const [isContactsModelOpened, setContactsModelOpened] = useState(false);
  const openContactsModal = () => setContactsModelOpened(true);
  const closeContactsModal = () => setContactsModelOpened(false);

  return (
    <ul>
      <li>
        <HeaderButton onClick={openContactsModal}>
          {contactsButtonName}
        </HeaderButton>
        <Modal isOpen={isContactsModelOpened} onClose={closeContactsModal}>
          fancy model
        </Modal>
      </li>
      <li>
        <HeaderButton> {aboutUsButtonName} </HeaderButton>
      </li>
      <li>
        <HeaderButton> {documentationButtonName} </HeaderButton>
      </li>
      <li>
        <HeaderButton> {loginButtonName} </HeaderButton>
      </li>
    </ul>
  );
}
