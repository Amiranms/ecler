import styles from "./ChatSideBar.module.css";
import AddTeamMember from "../AddTeamMember/AddTeamMember";
import { useState } from "react";
import SideBarActivityModal from "../SideBarActivityModal/SideBarActivityModal";

export default function Team() {
  const [isAddTeamPressed, setAddTeamPressed] = useState(false);
  const openAddTeamModal = () => setAddTeamPressed(true);
  const closeAddTeamModal = () => setAddTeamPressed(false);

  return (
    <div className={styles.teamContainer}>
      <div className={styles.teamMember}>
        <img src="/avatar1.png" />
      </div>
      <div className={styles.teamMember}>
        <img src="/avatar2.png" />
      </div>
      <div className={styles.teamMember}>
        <img src="/avatar3.png" />
      </div>
      <button className={styles.addTeamChatButton} onClick={openAddTeamModal}>
        <img src="/plus-add-button.png"></img>
      </button>
      {isAddTeamPressed && (
        <SideBarActivityModal
          isOpen={isAddTeamPressed}
          onClose={closeAddTeamModal}
        >
          <AddTeamMember></AddTeamMember>
        </SideBarActivityModal>
      )}
    </div>
  );
}
