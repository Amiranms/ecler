import styles from "./AddTeamMember.module.css";
import AddTeamMemberForm from "./AddTeamMemberForm.jsx";
import InvitationsList from "./InvitationsList.jsx";

export default function AddTeamMember() {
  return (
    <div className={styles.container}>
      <AddTeamMemberForm />
      <InvitationsList />
    </div>
  );
}
