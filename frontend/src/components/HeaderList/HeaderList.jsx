import HeaderButton from "../HeaderButton/HeaderButton";
import { createElement, useState } from "react";
import Modal from "../Modal/Modal";
import LogInSection from "../LogInSection";

const contactsButtonName = "contacts";
const aboutUsButtonName = "about us";
const documentationButtonName = "documentation";
const loginButtonName = "log in";

export const HeaderListInfo = {
  contactsButtonName: {
    description: (
      <div>
        <strong>Mstoyan Amiran Usubovich</strong> <br />
        Email: mstoian.au@phystech.edu <br />
        tg: @der_ami
      </div>
    ),
  },

  aboutUsButtonName: {
    description: (
      <div>
        <strong>Ecler</strong> <br />
        Platform for collaborative learning, collaborations, and inspiration
        search
        <br />
        The platform is equipped with a combined Miro-like workspace and AI
        chat.
      </div>
    ),
  },
  documentationButtonName: {
    description: (
      <div>
        <strong>No documentation!</strong> <br />
        Improvise.
      </div>
    ),
  },
  loginButtonName: {
    description: "Log in",
    data: <LogInSection></LogInSection>,
  },
};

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
          {HeaderListInfo.contactsButtonName.description}
        </Modal>
      </li>
      <li>
        <HeaderButton onClick={openAboutUsModal}>
          {aboutUsButtonName}
        </HeaderButton>
        <Modal isOpen={isAboutUsModalOpened} onClose={closeAboutUsModal}>
          {HeaderListInfo.aboutUsButtonName.description}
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
          {HeaderListInfo.documentationButtonName.description}
        </Modal>
      </li>

      <li>
        <HeaderButton onClick={openLogInModalOpened}>
          {loginButtonName}
        </HeaderButton>
        <Modal isOpen={isLogInModalOpened} onClose={closeLogInModalOpened}>
          {/* {HeaderListInfo.loginButtonName.description} */}
          {HeaderListInfo.loginButtonName.data}
        </Modal>
      </li>
    </ul>
  );
}
