import HeaderButton from "../HeaderButton/HeaderButton";
import { useState } from "react";
import Modal from "../Modal";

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
  const [isContactsModalOpened, setContactsModalOpened] = useState(false);
  const openContactsModal = () => setContactsModalOpened(true);
  const closeContactsModal = () => setContactsModalOpened(false);

  const [isAboutUsModalOpened, setAboutUsModalOpened] = useState(false);
  const openAboutUsModal = () => setAboutUsModalOpened(true);
  const closeAboutUsModal = () => setAboutUsModalOpened(false);

  const [isDocumentationModalOpened, setDocumentationModalOpened] =
    useState(false);
  const openDocumentationModal = () => setDocumentationModalOpened(true);
  const closeDocumentationModal = () => setDocumentationModalOpened(false);

  const [isLogInModalOpened, setLogInModalOpened] = useState(false);
  const openLogInModalOpened = () => setLogInModalOpened(true);
  const closeLogInModalOpened = () => setLogInModalOpened(false);

  return (
    <ul>
      <li>
        <HeaderButton onClick={openContactsModal}>
          {contactsButtonName}
        </HeaderButton>
        <Modal isOpen={isContactsModalOpened} onClose={closeContactsModal}>
          Contacts
        </Modal>
      </li>
      <li>
        <HeaderButton onClick={openAboutUsModal}>
          {aboutUsButtonName}
        </HeaderButton>
        <Modal isOpen={isAboutUsModalOpened} onClose={closeAboutUsModal}>
          About Us
        </Modal>
      </li>

      <li>
        <HeaderButton onClick={openDocumentationModal}>
          {documentationButtonName}
        </HeaderButton>
        <Modal
          isOpen={isDocumentationModalOpened}
          onClose={closeDocumentationModal}
        >
          Documentation
        </Modal>
      </li>

      <li>
        <HeaderButton onClick={openLogInModalOpened}>
          {loginButtonName}
        </HeaderButton>
        <Modal isOpen={isLogInModalOpened} onClose={closeLogInModalOpened}>
          Log In
        </Modal>
      </li>
    </ul>
  );
}
