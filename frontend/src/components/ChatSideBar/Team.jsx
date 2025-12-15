import styles from "./ChatSideBar.module.css";
import AddTeamMember from "../AddTeamMember/AddTeamMember";
import { useState } from "react";
import SideBarActivityModal from "../SideBarActivityModal/SideBarActivityModal";
import TeamMember from "./TeamMember";


// TODO: Mocked
export const TeamMembersList = [
  {
    avatarSrc: "/avatar1.png",
  },
  {
    avatarSrc: "/avatar2.png",
  },
  {
    avatarSrc: "/avatar3.png",
  },
];

export default function Team() {
  const [isAddTeamPressed, setAddTeamPressed] = useState(false);
  const openAddTeamModal = () => setAddTeamPressed(true);
  const closeAddTeamModal = () => setAddTeamPressed(false);

  return (
    <div className={styles.teamContainer}>
      {TeamMembersList.map((tm) => (
        <TeamMember avatarSrc={tm.avatarSrc} />
      ))}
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
